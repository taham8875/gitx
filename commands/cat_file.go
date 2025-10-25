package commands

import (
	"fmt"
	"os"

	"gitx/object"
)

func CatFileCommand(args []string) {
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: gitx cat-file <option> <object>\n")
		os.Exit(1)
	}

	flag := args[0]
	blobHash := args[1]

	if flag != "-p" {
		fmt.Fprintf(os.Stderr, "Unsupported flag %s\n", flag)
		os.Exit(1)
	}

	content, err := object.ReadBlob(blobHash)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading blob: %s\n", err)
		os.Exit(1)
	}

	fmt.Print(content)
}
