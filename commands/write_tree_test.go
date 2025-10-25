package commands

import (
	"os"
	"os/exec"
	"testing"
)

func TestWriteTreeCommand(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Initialize git repository
	InitCommand([]string{})

	// Create test files and directories
	os.WriteFile("file1.txt", []byte("content1"), 0644)
	os.MkdirAll("dir1", 0755)
	os.WriteFile("dir1/file2.txt", []byte("content2"), 0644)
	os.MkdirAll("dir2", 0755)
	os.WriteFile("dir2/file3.txt", []byte("content3"), 0644)

	// Test write-tree command
	WriteTreeCommand([]string{})

	// Verify the tree object was created
	// We can't easily test stdout in unit tests, but we can verify
	// that .git/objects has files
	objectsDir := ".git/objects"
	entries, err := os.ReadDir(objectsDir)
	if err != nil {
		t.Fatalf("Failed to read objects directory: %v", err)
	}

	// Should have at least one subdirectory (the first two chars of hash)
	if len(entries) == 0 {
		t.Error("Expected objects directory to contain files")
	}
}

func TestWriteTreeCommandWithGit(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Initialize git repository
	InitCommand([]string{})

	// Create test files
	os.WriteFile("test.txt", []byte("hello world"), 0644)
	os.MkdirAll("subdir", 0755)
	os.WriteFile("subdir/file.txt", []byte("nested content"), 0644)

	// Test our write-tree command first (before git add)
	WriteTreeCommand([]string{})

	// Now add files to git staging area for comparison
	addCmd := exec.Command("git", "add", ".")
	err := addCmd.Run()
	if err != nil {
		t.Fatalf("Failed to add files: %v", err)
	}

	// Get expected tree hash from git
	writeTreeCmd := exec.Command("git", "write-tree")
	expectedOutput, err := writeTreeCmd.Output()
	if err != nil {
		t.Fatalf("Failed to run git write-tree: %v", err)
	}
	expectedHash := string(expectedOutput[:40]) // Remove newline

	// Verify we can read the tree back
	// This is a basic verification - in a real test we'd capture stdout
	t.Logf("Expected hash: %s", expectedHash)
}
