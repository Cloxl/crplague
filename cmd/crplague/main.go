package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"crplague/internal/mount"
)

var version = "dev"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "mount":
		f := flag.NewFlagSet("mount", flag.ExitOnError)
		exts := f.String("extensions", "", "comma-separated text extensions")
		infectShebang := f.Bool("infect-shebang", false, "also convert a script's shebang line")
		debug := f.Bool("debug", false, "enable FUSE debug logging")
		_ = f.Parse(os.Args[2:])
		if f.NArg() != 1 {
			f.Usage()
			os.Exit(2)
		}
		err = mount.Run(f.Arg(0), mount.Options{Extensions: *exts, InfectShebang: *infectShebang, Debug: *debug})
	case "unmount":
		f := flag.NewFlagSet("unmount", flag.ExitOnError)
		_ = f.Parse(os.Args[2:])
		if f.NArg() != 1 {
			f.Usage()
			os.Exit(2)
		}
		err = mount.Unmount(f.Arg(0))
	case "demo":
		f := flag.NewFlagSet("demo", flag.ExitOnError)
		_ = f.Parse(os.Args[2:])
		dir := "crplague-demo"
		if f.NArg() == 1 {
			dir = f.Arg(0)
		}
		err = demo(dir)
	case "version", "--version", "-v":
		fmt.Println(version)
	case "help", "--help", "-h":
		usage()
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "crplague:", err)
		os.Exit(1)
	}
}

func demo(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(abs, 0755); err != nil {
		return err
	}
	files := map[string]string{
		"hello.txt": "hello\nfrom crplague\n",
		"README.md": "# Demo\nCRLF conversion test.\n",
		"safe.sh":   "#!/bin/sh\necho 'test'\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(abs, name), []byte(body), 0644); err != nil {
			return err
		}
	}
	fmt.Printf("Demo created at %s\nNext: crplague mount %q\n", abs, abs)
	return nil
}

func usage() {
	fmt.Fprintln(os.Stderr, `crplague - scoped CRLF prank filesystem

Usage:
  crplague mount [--extensions=.txt,.md,.sh] [--infect-shebang] DIRECTORY
  crplague unmount DIRECTORY
  crplague demo [DIRECTORY]
  crplague version`)
}
