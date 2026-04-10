package classpath

import (
	"os"
	"path/filepath"
	"strings"
)

// Entry 表示一个类路径条目，可从中读取 .class 文件数据。
type Entry interface {
	// ReadClass 读取指定类名对应的字节码（类名使用 "/" 分隔，不含 ".class" 后缀）。
	ReadClass(className string) ([]byte, Entry, error)
	// String 返回路径字符串表示。
	String() string
}

// NewEntry 根据路径字符串创建合适的 Entry 实现。
func NewEntry(path string) Entry {
	if strings.Contains(path, string(os.PathListSeparator)) {
		return newCompositeEntry(path)
	}
	if strings.HasSuffix(path, "*") {
		return newWildcardEntry(path)
	}
	if strings.HasSuffix(path, ".jar") || strings.HasSuffix(path, ".JAR") ||
		strings.HasSuffix(path, ".zip") || strings.HasSuffix(path, ".ZIP") {
		return newZipEntry(path)
	}
	return newDirEntry(path)
}

// Classpath 持有 bootstrap、extension 和 user 三段类路径。
type Classpath struct {
	bootClasspath Entry
	extClasspath  Entry
	userClasspath Entry
}

// Parse 根据 jreOption 和 cpOption 构建 Classpath。
func Parse(jreOption, cpOption string) (*Classpath, error) {
	cp := &Classpath{}
	if err := cp.parseBootAndExtClasspath(jreOption); err != nil {
		return nil, err
	}
	cp.parseUserClasspath(cpOption)
	return cp, nil
}

func (cp *Classpath) parseBootAndExtClasspath(jreOption string) error {
	jreDir := getJreDir(jreOption)
	// bootstrap classpath: jre/lib/*.jar
	jreLibPath := filepath.Join(jreDir, "lib", "*")
	cp.bootClasspath = newWildcardEntry(jreLibPath)
	// extension classpath: jre/lib/ext/*.jar
	jreExtPath := filepath.Join(jreDir, "lib", "ext", "*")
	cp.extClasspath = newWildcardEntry(jreExtPath)
	return nil
}

func (cp *Classpath) parseUserClasspath(cpOption string) {
	if cpOption == "" {
		cpOption = "."
	}
	cp.userClasspath = NewEntry(cpOption)
}

func getJreDir(jreOption string) string {
	if jreOption != "" {
		if _, err := os.Stat(jreOption); err == nil {
			return jreOption
		}
	}
	if jreDir := filepath.Join(".", "jre"); dirExists(jreDir) {
		return jreDir
	}
	if javaHome := os.Getenv("JAVA_HOME"); javaHome != "" {
		return filepath.Join(javaHome, "jre")
	}
	panic("cannot find jre directory!")
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// ReadClass 按 bootstrap → extension → user 顺序搜索并读取类文件。
func (cp *Classpath) ReadClass(className string) ([]byte, Entry, error) {
	className = strings.ReplaceAll(className, ".", "/")
	if data, entry, err := cp.bootClasspath.ReadClass(className); err == nil {
		return data, entry, nil
	}
	if data, entry, err := cp.extClasspath.ReadClass(className); err == nil {
		return data, entry, nil
	}
	return cp.userClasspath.ReadClass(className)
}

func (cp *Classpath) String() string {
	return cp.userClasspath.String()
}
