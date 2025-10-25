package object

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type TreeEntry struct {
	Mode int    // File mode (e.g., 100644 for regular file, 100755 for executable file, 40000 for directory)
	Type string // Object type (e.g., "blob", "tree")
	Name string // File or directory name
	Hash []byte // SHA-1 hash of the object
}

func ReadTree(hash string) ([]TreeEntry, error) {
	// construct the path to the tree object
	objectPath := ".git/objects/" + hash[:2] + "/" + hash[2:]

	// read the compressed object file
	file, err := os.Open(objectPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open object file: %v", err)
	}

	defer file.Close()

	zlibReader, err := zlib.NewReader(file)
	if err != nil {
		return nil, fmt.Errorf("failed to create zlib reader: %v", err)
	}
	defer zlibReader.Close()

	decompressedData, err := io.ReadAll(zlibReader)
	if err != nil {
		return nil, fmt.Errorf("failed to read decompressed data: %v", err)
	}

	return parseTreeObject(decompressedData)
}

func parseTreeObject(data []byte) ([]TreeEntry, error) {
	nullIndex := bytes.IndexByte(data, 0)
	if nullIndex == -1 {
		return nil, fmt.Errorf("invalid tree object format")
	}

	// verfiy header format "tree <size>\0"
	header := string(data[:nullIndex])
	if !strings.HasPrefix(header, "tree ") {
		return nil, fmt.Errorf("invalid tree object header")
	}

	// skip the header and the null byte
	content := data[nullIndex+1:]
	var entries []TreeEntry

	for len(content) > 0 {
		entry, remaining, err := parseTreeEntry(content)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
		content = remaining

	}

	return entries, nil
}

func parseTreeEntry(data []byte) (TreeEntry, []byte, error) {
	var entry TreeEntry

	// find space between mode and name
	spaceIndex := bytes.IndexByte(data, ' ')
	if spaceIndex == -1 {
		return entry, nil, fmt.Errorf("invalid tree entry format: missing space")
	}

	// parse mode (can be 5 or 6 characters) - Git stores modes in octal
	modeString := string(data[:spaceIndex])
	mode, err := strconv.ParseInt(modeString, 8, 0)
	if err != nil {
		return entry, nil, fmt.Errorf("invalid mode in tree entry: %v", err)
	}
	entry.Mode = int(mode)

	// determine type based on mode
	if entry.Mode == 16384 { // 40000 in octal = 16384 in decimal
		entry.Type = "tree"
	} else {
		entry.Type = "blob"
	}

	// find null byte between name and hash
	nullIndex := bytes.IndexByte(data[spaceIndex+1:], 0)
	if nullIndex == -1 {
		return entry, nil, fmt.Errorf("invalid tree entry format: missing null byte")
	}

	// parse the name
	entry.Name = string(data[spaceIndex+1 : spaceIndex+1+nullIndex])

	// parse the 20-byte raw hash
	hashStart := spaceIndex + 1 + nullIndex + 1
	if len(data) < hashStart+20 {
		return entry, nil, fmt.Errorf("invalid tree entry format: hash too short")
	}

	entry.Hash = make([]byte, 20)
	copy(entry.Hash, data[hashStart:hashStart+20])

	// return the remaining data
	remaining := data[hashStart+20:]
	return entry, remaining, nil
}
