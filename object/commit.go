package object

import (
	"bytes"
	"crypto/sha1"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func WriteCommit(treeSHA, parentSHA, message string) (string, error) {
	now := time.Now()
	timestamp := now.Unix()
	timezone := "+0000" // use UTC for simplicity

	// hardcode author and committer information for simplicity
	authorName := "Test Author"
	authorEmail := "test@example.com"
	committerName := "Test Committer"
	committerEmail := "test@example.com"

	var commitContent bytes.Buffer

	// Header lines
	commitContent.WriteString(fmt.Sprintf("tree %s\n", treeSHA))
	commitContent.WriteString(fmt.Sprintf("parent %s\n", parentSHA))
	commitContent.WriteString(fmt.Sprintf("author %s <%s> %d %s\n", authorName, authorEmail, timestamp, timezone))
	commitContent.WriteString(fmt.Sprintf("committer %s <%s> %d %s\n", committerName, committerEmail, timestamp, timezone))

	// Blank line
	commitContent.WriteString("\n")

	// Commit message
	commitContent.WriteString(message)
	commitContent.WriteString("\n")

	// Create the commit header: "commit <size>\0"
	content := commitContent.Bytes()
	header := fmt.Sprintf("commit %d\x00", len(content))
	fullData := append([]byte(header), content...)

	// calculate SHA-1 hash
	hash := sha1.Sum(fullData)
	hashStr := fmt.Sprintf("%x", hash)

	// create object path
	objectDir := filepath.Join(".git", "objects", hashStr[:2])
	err := os.MkdirAll(objectDir, 0755)
	if err != nil {
		return "", fmt.Errorf("failed to create object directory: %v", err)
	}

	// compress and write
	compressedData, err := CompressData(fullData)
	if err != nil {
		return "", fmt.Errorf("failed to compress commit data: %v", err)
	}
	objectPath := filepath.Join(objectDir, hashStr[2:])
	err = os.WriteFile(objectPath, compressedData, 0644)
	if err != nil {
		return "", fmt.Errorf("failed to write commit object file: %v", err)
	}

	return hashStr, nil
}
