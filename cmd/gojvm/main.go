package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hedongyang/gojvm/pkg/classfile"
	"github.com/hedongyang/gojvm/pkg/classpath"
)

// Cmd holds parsed command line arguments
type Cmd struct {
	helpFlag    bool
	versionFlag bool
	verboseFlag bool
	cpOption    string
	jreOption   string
	class       string
	args        []string
}

func parseCmd() *Cmd {
	cmd := &Cmd{}
	flag.Usage = printUsage
	flag.BoolVar(&cmd.helpFlag, "help", false, "print help message")
	flag.BoolVar(&cmd.helpFlag, "?", false, "print help message")
	flag.BoolVar(&cmd.versionFlag, "version", false, "print version and exit")
	flag.BoolVar(&cmd.verboseFlag, "verbose", false, "enable verbose output")
	flag.StringVar(&cmd.cpOption, "classpath", "", "classpath")
	flag.StringVar(&cmd.cpOption, "cp", "", "classpath")
	flag.Parse()

	args := flag.Args()
	if len(args) > 0 {
		cmd.class = args[0]
		cmd.args = args[1:]
	}
	return cmd
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "Usage: %s [-options] class [args...]\n", os.Args[0])
}

func main() {
	cmd := parseCmd()

	if cmd.versionFlag {
		fmt.Println("GoJVM version 0.0.1 (Go runtime)")
		return
	}
	if cmd.helpFlag || cmd.class == "" {
		printUsage()
		return
	}

	startJVM(cmd)
}

func startJVM(cmd *Cmd) {
	// Phase 1 — 解析 classpath
	cp, err := classpath.Parse(cmd.jreOption, cmd.cpOption)
	if err != nil {
		fmt.Printf("[GoJVM] Error: %s\n", err)
		return
	}
	if cmd.verboseFlag {
		fmt.Printf("[GoJVM] classpath: %s\n", cp)
	}

	// 支持两种输入格式：
	//   java HelloWorld          → class = "HelloWorld"
	//   java path/to/HelloWorld.class → class = "path/to/HelloWorld"
	className := cmd.class
	className = stripClassSuffix(className)
	className = toClassName(className)

	if cmd.verboseFlag {
		fmt.Printf("[GoJVM] loading class: %s\n", className)
	}

	// 从 classpath 加载类字节码
	data, entry, err := cp.ReadClass(className)
	if err != nil {
		fmt.Printf("[GoJVM] Error: could not find or load class %s\n", cmd.class)
		return
	}
	if cmd.verboseFlag {
		fmt.Printf("[GoJVM] class loaded from: %s (%d bytes)\n", entry, len(data))
	}

	// 解析 Class 文件
	cf, err := classfile.Parse(data)
	if err != nil {
		fmt.Printf("[GoJVM] Error: could not parse class file: %s\n", err)
		return
	}

	if cmd.verboseFlag {
		fmt.Printf("[GoJVM] class: %s, super: %s\n", cf.ClassName(), cf.SuperClassName())
		fmt.Println(cf.ConstantPool.String())
	}

	fmt.Printf("[GoJVM] Successfully loaded class %s (%d bytes)\n", cmd.class, len(data))
}

// stripClassSuffix 去掉 ".class" 后缀
func stripClassSuffix(name string) string {
	if len(name) > 6 && name[len(name)-6:] == ".class" {
		return name[:len(name)-6]
	}
	return name
}

// toClassName 将文件路径转为类名（/ 和 \ 替换为 .）
func toClassName(name string) string {
	name = strings.ReplaceAll(name, "/", ".")
	name = strings.ReplaceAll(name, string(filepath.Separator), ".")
	return name
}
