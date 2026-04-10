package main

import (
	"flag"
	"fmt"
	"os"
)

// Cmd holds parsed command line arguments
type Cmd struct {
	helpFlag    bool
	versionFlag bool
	verboseFlag bool
	cpOption    string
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

	// TODO: Phase 1 — 初始化类路径
	// TODO: Phase 3 — 初始化类加载器
	// TODO: Phase 4 — 加载并执行 main 方法
	fmt.Printf("[GoJVM] Loading class: %s\n", cmd.class)
	fmt.Printf("[GoJVM] Classpath: %s\n", cmd.cpOption)
	fmt.Println("[GoJVM] Interpreter not yet implemented. See PLAN.md for roadmap.")
}
