package object

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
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

func WriteTree(dir string) (string, error) {
	entries, err := buildTreeEntries(dir)
	if err != nil {
		return "", err
	}

	// sort entries by name for consistent output
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name < entries[j].Name
	})

	return writeTreeObject(entries)
}

// recursively build tree entries from the given directory
func buildTreeEntries(dir string) ([]TreeEntry, error) {
	var entries []TreeEntry

	// read dir content
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory %s: %v", dir, err)
	}

	for _, item := range items {
		// skip the .git directory
		if item.Name() == ".git" {
			continue
		}

		itemPath := filepath.Join(dir, item.Name())

		if item.IsDir() {
			// recursively write sub-tree
			subEntries, err := buildTreeEntries(itemPath)
			if err != nil {
				return nil, err
			}

			// sort sub-entries by name
			sort.Slice(subEntries, func(i, j int) bool {
				return subEntries[i].Name < subEntries[j].Name
			})

			// create tree object for this dir
			treeHash, err := writeTreeObject(subEntries)
			if err != nil {
				return nil, err
			}

			hashBytes, err := hex.DecodeString(treeHash)
			if err != nil {
				return nil, fmt.Errorf("failed to decode tree hash: %v", err)
			}

			entries = append(entries, TreeEntry{
				Mode: 16384, // 40000 in octal
				Type: "tree",
				Name: item.Name(),
				Hash: hashBytes,
			})
		} else {
			// it is a file, create blob object
			content, err := os.ReadFile(itemPath)

			if err != nil {
				return nil, fmt.Errorf("failed to read file %s: %v", itemPath, err)
			}

			// write blob object
			blobHash, err := WriteBlob(string(content))
			if err != nil {
				return nil, err
			}

			hashBytes, err := hex.DecodeString(blobHash)
			if err != nil {
				return nil, fmt.Errorf("failed to decode blob hash: %v", err)
			}

			mode := 33188 // 100644 in octal
			itemInfo, err := item.Info()
			if err != nil {
				return nil, fmt.Errorf("failed to get file info for %s: %v", itemPath, err)
			}

			if itemInfo.Mode()&0111 != 0 { // check if executable
				mode = 33261 // 100755 in octal
			}

			entries = append(entries, TreeEntry{
				Mode: mode,
				Type: "blob",
				Name: item.Name(),
				Hash: hashBytes,
			})
		}
	}

	return entries, nil
}

// writeTreeObject writes a tree object to .git/objects and returns its hash
func writeTreeObject(entries []TreeEntry) (string, error) {
	var treeContent bytes.Buffer

	// add entries to tree content
	for _, entry := range entries {
		// format: "<mode> <name>\0<20-byte raw hash>"
		// For directories, use 5 digits (40000), for files use 6 digits (100644)
		if entry.Mode == 16384 { // 40000 in octal
			treeContent.WriteString("40000")
		} else {
			treeContent.WriteString(fmt.Sprintf("%06o", entry.Mode))
		}
		treeContent.WriteByte(' ')
		treeContent.WriteString(entry.Name)
		treeContent.WriteByte(0)
		treeContent.Write(entry.Hash)
	}

	// Create the tree header
	header := fmt.Sprintf("tree %d\x00", treeContent.Len())

	// Combine header and content
	fullData := append([]byte(header), treeContent.Bytes()...)

	// calculate SHA-1 hash
	hash := sha1.Sum(fullData)

	hashStr := fmt.Sprintf("%x", hash)

	// create object path
	objectDir := filepath.Join(".git", "objects", hashStr[:2])
	err := os.MkdirAll(objectDir, 0755)
	if err != nil {
		return "", fmt.Errorf("failed to create object directory: %v", err)
	}

	objectPath := filepath.Join(objectDir, hashStr[2:])

	compressedData, err := CompressData(fullData)
	if err != nil {
		return "", fmt.Errorf("failed to compress tree data: %v", err)
	}

	// write the object file
	err = os.WriteFile(objectPath, compressedData, 0644)
	if err != nil {
		return "", fmt.Errorf("failed to write tree object file: %v", err)
	}

	return hashStr, nil
}
