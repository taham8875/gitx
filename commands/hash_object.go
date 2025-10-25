package commands

import (
	"fmt"
	"os"

	"gitx/object"
)

func HashObjectCommand(args []string) {
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: gitx hash-object <option> <object>\n")
		os.Exit(1)
	}

	flag := args[0]
	filename := args[1]

	if flag != "-w" {
		fmt.Fprintf(os.Stderr, "Unsupported flag %s\n", flag)
		os.Exit(1)
	}

	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %s\n", err)
		os.Exit(1)
	}

	hash, err := object.WriteBlob(string(content))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing blob: %s\n", err)
		os.Exit(1)
	}

	fmt.Println(hash)
}
