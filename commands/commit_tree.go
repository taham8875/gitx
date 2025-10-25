package commands

import (
	"fmt"
	"gitx/object"
	"os"
)

func CommitTreeCommand(args []string) {
	if len(args) < 5 {
		fmt.Fprintf(os.Stderr, "usage: gitx commit-tree <tree_sha> -p <parent_sha> -m <message>\n")
		os.Exit(1)
	}

	treeSHA := args[0]
	// args[1] is "-p"
	parentSHA := args[2]
	// args[3] is "-m"
	message := args[4]

	hash, err := object.WriteCommit(treeSHA, parentSHA, message)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing commit: %s\n", err)
		os.Exit(1)
	}

	fmt.Println(hash)
}
