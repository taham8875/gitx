package object

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func CheckoutCommit(commitSHA string) error {
	// Read commit object
	commitData, err := readObjectData(commitSHA)
	if err != nil {
		return fmt.Errorf("failed to read commit: %v", err)
	}

	// Parse commit to get tree SHA
	treeSHA, err := parseCommitTree(commitData)
	if err != nil {
		return fmt.Errorf("failed to parse commit: %v", err)
	}

	// Checkout tree
	return checkoutTree(treeSHA, ".")
}

func readObjectData(sha string) ([]byte, error) {
	// Read from .git/objects
	objectPath := ".git/objects/" + sha[:2] + "/" + sha[2:]
	file, err := os.Open(objectPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	zlibReader, err := zlib.NewReader(file)
	if err != nil {
		return nil, err
	}
	defer zlibReader.Close()

	return io.ReadAll(zlibReader)
}

func parseCommitTree(commitData []byte) (string, error) {
	// Find null byte separator
	nullIndex := bytes.IndexByte(commitData, 0)
	if nullIndex == -1 {
		return "", fmt.Errorf("invalid commit format: no null separator")
	}

	// Parse header: "commit size\0"
	header := string(commitData[:nullIndex])
	if !strings.HasPrefix(header, "commit ") {
		return "", fmt.Errorf("invalid commit header: %s", header)
	}

	// Parse content
	content := string(commitData[nullIndex+1:])
	lines := strings.Split(content, "\n")

	// Find tree line
	for _, line := range lines {
		if strings.HasPrefix(line, "tree ") {
			treeSHA := strings.TrimPrefix(line, "tree ")
			if len(treeSHA) == 40 {
				return treeSHA, nil
			}
		}
	}

	return "", fmt.Errorf("no tree found in commit")
}

func checkoutTree(treeSHA, targetDir string) error {
	// Read tree object
	treeData, err := readObjectData(treeSHA)
	if err != nil {
		return fmt.Errorf("failed to read tree: %v", err)
	}

	// Parse tree entries
	entries, err := parseTreeObjectForCheckout(treeData)
	if err != nil {
		return fmt.Errorf("failed to parse tree: %v", err)
	}

	// Process each entry
	for _, entry := range entries {
		entryPath := filepath.Join(targetDir, entry.Name)
		entryHash := hex.EncodeToString(entry.Hash)

		if entry.Type == "tree" {
			// Create directory and recurse
			err := os.MkdirAll(entryPath, 0755)
			if err != nil {
				return fmt.Errorf("failed to create directory %s: %v", entryPath, err)
			}
			err = checkoutTree(entryHash, entryPath)
			if err != nil {
				return fmt.Errorf("failed to checkout subtree %s: %v", entryPath, err)
			}
		} else if entry.Type == "blob" {
			// Create file
			err := checkoutBlob(entryHash, entryPath, entry.Mode)
			if err != nil {
				return fmt.Errorf("failed to checkout blob %s: %v", entryPath, err)
			}
		}
	}

	return nil
}

func checkoutBlob(blobSHA, filePath string, mode int) error {
	// Read blob data
	blobData, err := readObjectData(blobSHA)
	if err != nil {
		return fmt.Errorf("failed to read blob: %v", err)
	}

	// Parse blob content
	content, err := parseBlobContent(blobData)
	if err != nil {
		return fmt.Errorf("failed to parse blob: %v", err)
	}

	// Create directory if needed
	dir := filepath.Dir(filePath)
	err = os.MkdirAll(dir, 0755)
	if err != nil {
		return fmt.Errorf("failed to create directory %s: %v", dir, err)
	}

	// Write file
	err = os.WriteFile(filePath, content, os.FileMode(mode))
	if err != nil {
		return fmt.Errorf("failed to write file %s: %v", filePath, err)
	}

	return nil
}

func parseBlobContent(blobData []byte) ([]byte, error) {
	// Find null byte separator
	nullIndex := bytes.IndexByte(blobData, 0)
	if nullIndex == -1 {
		return nil, fmt.Errorf("invalid blob format: no null separator")
	}

	// Parse header: "blob size\0"
	header := string(blobData[:nullIndex])
	if !strings.HasPrefix(header, "blob ") {
		return nil, fmt.Errorf("invalid blob header: %s", header)
	}

	// Return content after null byte
	return blobData[nullIndex+1:], nil
}

func parseTreeObjectForCheckout(data []byte) ([]TreeEntry, error) {
	nullIndex := bytes.IndexByte(data, 0)
	if nullIndex == -1 {
		return nil, fmt.Errorf("invalid tree object format")
	}

	// Verify header format "tree <size>\0"
	header := string(data[:nullIndex])
	if !strings.HasPrefix(header, "tree ") {
		return nil, fmt.Errorf("invalid tree object header")
	}

	// Skip the header and the null byte
	content := data[nullIndex+1:]
	var entries []TreeEntry

	for len(content) > 0 {
		entry, remaining, err := parseTreeEntryForCheckout(content)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
		content = remaining
	}

	return entries, nil
}

func parseTreeEntryForCheckout(data []byte) (TreeEntry, []byte, error) {
	var entry TreeEntry

	// Find space between mode and name
	spaceIndex := bytes.IndexByte(data, ' ')
	if spaceIndex == -1 {
		return entry, nil, fmt.Errorf("invalid tree entry format: missing space")
	}

	// Parse mode (can be 5 or 6 characters) - Git stores modes in octal
	modeString := string(data[:spaceIndex])
	mode, err := strconv.ParseInt(modeString, 8, 0)
	if err != nil {
		return entry, nil, fmt.Errorf("invalid mode in tree entry: %v", err)
	}
	entry.Mode = int(mode)

	// Determine type based on mode
	if entry.Mode == 16384 { // 40000 in octal = 16384 in decimal
		entry.Type = "tree"
	} else {
		entry.Type = "blob"
	}

	// Find null byte between name and hash
	nullIndex := bytes.IndexByte(data[spaceIndex+1:], 0)
	if nullIndex == -1 {
		return entry, nil, fmt.Errorf("invalid tree entry format: missing null byte")
	}

	// Parse the name
	entry.Name = string(data[spaceIndex+1 : spaceIndex+1+nullIndex])

	// Parse the 20-byte raw hash
	hashStart := spaceIndex + 1 + nullIndex + 1
	if len(data) < hashStart+20 {
		return entry, nil, fmt.Errorf("invalid tree entry format: hash too short")
	}

	entry.Hash = make([]byte, 20)
	copy(entry.Hash, data[hashStart:hashStart+20])

	// Return the remaining data
	remaining := data[hashStart+20:]
	return entry, remaining, nil
}
