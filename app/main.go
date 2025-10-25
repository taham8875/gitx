package main

import (
	"fmt"
	"os"

	"gitx/commands"
)

// Usage: your_program.sh <command> <arg1> <arg2> ...
func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	// fmt.Fprintf(os.Stderr, "Logs from your program will appear here!\n")

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: gitx <command> [<args>...]\n")
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "init":
		commands.InitCommand(args)
	case "cat-file":
		commands.CatFileCommand(args)
	case "hash-object":
		commands.HashObjectCommand(args)
	case "ls-tree":
		commands.LsTreeCommand(args)
	case "write-tree":
		commands.WriteTreeCommand(args)
	case "commit-tree":
		commands.CommitTreeCommand(args)
	case "clone":
		commands.CloneCommand(args)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command %s\n", command)
		os.Exit(1)
	}
}
