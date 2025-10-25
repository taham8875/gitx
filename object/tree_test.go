package object

import (
	"bytes"
	"os"
	"os/exec"
	"testing"
)

func TestReadTree(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Initialize git repository
	initCmd := exec.Command("git", "init")
	err := initCmd.Run()
	if err != nil {
		t.Fatalf("Failed to initialize git repository: %v", err)
	}

	// Create test files
	os.WriteFile("file1", []byte("content1"), 0644)
	os.WriteFile("file2", []byte("content2"), 0644)

	// Add files to git
	addCmd := exec.Command("git", "add", ".")
	err = addCmd.Run()
	if err != nil {
		t.Fatalf("Failed to add files: %v", err)
	}

	// Create a commit to get a tree object
	commitCmd := exec.Command("git", "commit", "-m", "test commit")
	commitCmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@test.com", "GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@test.com")
	err = commitCmd.Run()
	if err != nil {
		t.Fatalf("Failed to create commit: %v", err)
	}

	// Get the tree hash
	treeHashCmd := exec.Command("git", "rev-parse", "HEAD^{tree}")
	output, err := treeHashCmd.Output()
	if err != nil {
		t.Fatalf("Failed to get tree hash: %v", err)
	}
	treeHash := string(bytes.TrimSpace(output))

	// Test reading the tree
	entries, err := ReadTree(treeHash)
	if err != nil {
		t.Errorf("ReadTree failed: %v", err)
	}

	// Verify we have the expected entries
	if len(entries) != 2 {
		t.Errorf("Expected 2 entries, got %d", len(entries))
	}

	// Verify entries are sorted by name
	if entries[0].Name > entries[1].Name {
		t.Error("Entries should be sorted by name")
	}

	// Verify entry properties
	for _, entry := range entries {
		if entry.Type != "blob" {
			t.Errorf("Expected type 'blob', got %s", entry.Type)
		}
		if entry.Mode != 33188 { // 100644 in octal = 33188 in decimal
			t.Errorf("Expected mode 33188 (100644 octal), got %d", entry.Mode)
		}
		if len(entry.Hash) != 20 {
			t.Errorf("Expected 20-byte hash, got %d bytes", len(entry.Hash))
		}
	}
}

func TestReadTreeNonExistent(t *testing.T) {
	// Test reading non-existent tree
	_, err := ReadTree("nonexistent123456789012345678901234567890")
	if err == nil {
		t.Error("Expected error for non-existent tree")
	}
}

func TestReadTreeWithDirectories(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Initialize git repository
	initCmd := exec.Command("git", "init")
	err := initCmd.Run()
	if err != nil {
		t.Fatalf("Failed to initialize git repository: %v", err)
	}

	// Create test files and directories
	os.MkdirAll("dir1", 0755)
	os.WriteFile("file1", []byte("content1"), 0644)
	os.WriteFile("dir1/file2", []byte("content2"), 0644)

	// Add files to git
	addCmd := exec.Command("git", "add", ".")
	err = addCmd.Run()
	if err != nil {
		t.Fatalf("Failed to add files: %v", err)
	}

	// Create a commit to get a tree object
	commitCmd := exec.Command("git", "commit", "-m", "test commit")
	commitCmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@test.com", "GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@test.com")
	err = commitCmd.Run()
	if err != nil {
		t.Fatalf("Failed to create commit: %v", err)
	}

	// Get the tree hash
	treeHashCmd := exec.Command("git", "rev-parse", "HEAD^{tree}")
	output, err := treeHashCmd.Output()
	if err != nil {
		t.Fatalf("Failed to get tree hash: %v", err)
	}
	treeHash := string(bytes.TrimSpace(output))

	// Test reading the tree
	entries, err := ReadTree(treeHash)
	if err != nil {
		t.Errorf("ReadTree failed: %v", err)
	}

	// Verify we have both file and directory entries
	var hasFile, hasDir bool
	for _, entry := range entries {
		if entry.Type == "blob" && entry.Name == "file1" {
			hasFile = true
		}
		if entry.Type == "tree" && entry.Name == "dir1" {
			hasDir = true
		}
	}

	if !hasFile {
		t.Error("Expected to find file1 entry")
	}
	if !hasDir {
		t.Error("Expected to find dir1 entry")
	}
}
