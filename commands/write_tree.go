package commands

import (
	"fmt"
	"gitx/object"
	"os"
)

func WriteTreeCommand(args []string) {
	if len(args) != 0 {
		fmt.Fprintf(os.Stderr, "usage: gitx write-tree\n")
		os.Exit(1)
	}

	hash, err := object.WriteTree(".")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing tree: %s\n", err)
		os.Exit(1)
	}

	fmt.Println(hash)
}
