package commands

import (
	"encoding/hex"
	"fmt"
	"gitx/object"
	"os"
	"sort"
)

func LsTreeCommand(args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "usage: gitx ls-tree [--name-only] <tree-ish>\n")
		os.Exit(1)
	}

	nameOnly := false
	var treeish string

	if len(args) >= 2 && args[0] == "--name-only" {
		nameOnly = true
		treeish = args[1]
	} else {
		treeish = args[0]
	}

	entries, err := object.ReadTree(treeish)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading tree: %s\n", err)
		os.Exit(1)
	}

	// sort entries by name for consistent output
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name < entries[j].Name
	})

	for _, entry := range entries {
		if nameOnly {
			fmt.Println(entry.Name)
		} else {
			// Convert 20-byte hash to hex string
			hashStr := hex.EncodeToString(entry.Hash)
			fmt.Printf("%06o %s %s\t%s\n", entry.Mode, entry.Type, hashStr, entry.Name)
		}
	}
}
