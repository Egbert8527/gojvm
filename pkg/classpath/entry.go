package classpath

import (
	"archive/zip"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// dirEntry 表示目录类型的类路径条目。
type dirEntry struct {
	absDir string
}

func newDirEntry(path string) *dirEntry {
	absDir, err := filepath.Abs(path)
	if err != nil {
		panic(err)
	}
	return &dirEntry{absDir}
}

func (e *dirEntry) ReadClass(className string) ([]byte, Entry, error) {
	fileName := filepath.Join(e.absDir, className+".class")
	data, err := os.ReadFile(fileName)
	return data, e, err
}

func (e *dirEntry) String() string {
	return e.absDir
}

// zipEntry 表示 JAR/ZIP 文件类型的类路径条目。
type zipEntry struct {
	absPath string
}

func newZipEntry(path string) *zipEntry {
	absPath, err := filepath.Abs(path)
	if err != nil {
		panic(err)
	}
	return &zipEntry{absPath}
}

func (e *zipEntry) ReadClass(className string) ([]byte, Entry, error) {
	r, err := zip.OpenReader(e.absPath)
	if err != nil {
		return nil, nil, err
	}
	defer r.Close()

	className = strings.ReplaceAll(className, ".", "/")
	for _, f := range r.File {
		if f.Name == className+".class" {
			rc, err := f.Open()
			if err != nil {
				return nil, nil, err
			}
			defer rc.Close()
			data := make([]byte, f.UncompressedSize64)
			_, err = rc.Read(data)
			return data, e, err
		}
	}
	return nil, nil, fmt.Errorf("class not found: %s in %s", className, e.absPath)
}

func (e *zipEntry) String() string {
	return e.absPath
}

// compositeEntry 表示由多个条目组成的复合类路径（用 os.PathListSeparator 分隔）。
type compositeEntry []Entry

func newCompositeEntry(pathList string) compositeEntry {
	var entries compositeEntry
	for _, path := range filepath.SplitList(pathList) {
		entries = append(entries, NewEntry(path))
	}
	return entries
}

func (e compositeEntry) ReadClass(className string) ([]byte, Entry, error) {
	for _, entry := range e {
		data, from, err := entry.ReadClass(className)
		if err == nil {
			return data, from, nil
		}
	}
	return nil, nil, fmt.Errorf("class not found: %s", className)
}

func (e compositeEntry) String() string {
	strs := make([]string, len(e))
	for i, entry := range e {
		strs[i] = entry.String()
	}
	return strings.Join(strs, string(os.PathListSeparator))
}

// wildcardEntry 展开目录下所有 .jar 文件。
type wildcardEntry struct {
	compositeEntry
}

func newWildcardEntry(path string) wildcardEntry {
	baseDir := path[:len(path)-1] // 去掉末尾的 *
	var entries compositeEntry
	_ = filepath.Walk(baseDir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() && p != baseDir {
			return errors.New("skip") // 不递归子目录
		}
		if strings.HasSuffix(p, ".jar") || strings.HasSuffix(p, ".JAR") {
			entries = append(entries, newZipEntry(p))
		}
		return nil
	})
	return wildcardEntry{entries}
}
