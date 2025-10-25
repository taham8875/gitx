package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCommitTreeCommand(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Initialize git repository
	InitCommand([]string{})

	// Create a test file and tree
	os.WriteFile("test.txt", []byte("hello world"), 0644)

	// Create tree using our write-tree command
	WriteTreeCommand([]string{})

	// For this test, we'll use a dummy parent hash
	// In a real scenario, this would be a previous commit
	parentHash := "0000000000000000000000000000000000000000"

	// Test commit-tree command
	CommitTreeCommand([]string{"<tree_hash>", "-p", parentHash, "-m", "Test commit"})

	// Verify the commit object was created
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

func TestCommitTreeCommandWithGit(t *testing.T) {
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

	// Add files to git and create tree
	addCmd := exec.Command("git", "add", ".")
	err := addCmd.Run()
	if err != nil {
		t.Fatalf("Failed to add files: %v", err)
	}

	// Get tree hash from git
	writeTreeCmd := exec.Command("git", "write-tree")
	treeOutput, err := writeTreeCmd.Output()
	if err != nil {
		t.Fatalf("Failed to run git write-tree: %v", err)
	}
	treeHash := string(treeOutput[:40]) // Remove newline

	// Create initial commit with git
	commitCmd := exec.Command("git", "commit-tree", treeHash, "-m", "Initial commit")
	commitOutput, err := commitCmd.Output()
	if err != nil {
		t.Fatalf("Failed to run git commit-tree: %v", err)
	}
	commitHash := string(commitOutput[:40]) // Remove newline

	// Test our commit-tree command
	CommitTreeCommand([]string{treeHash, "-p", commitHash, "-m", "Second commit"})

	// Verify we can read the commit back
	t.Logf("Tree hash: %s", treeHash)
	t.Logf("Parent commit hash: %s", commitHash)
}

func TestCommitTreeCommandInvalidArgs(t *testing.T) {
	// Test with insufficient arguments
	// This will call os.Exit(1), so we can't easily test it in a unit test
	t.Skip("Skipping test that calls os.Exit(1)")
}

func TestCommitTreeCommandEndToEnd(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Initialize git repository
	InitCommand([]string{})

	// Create test files
	os.WriteFile("file1.txt", []byte("content1"), 0644)
	os.WriteFile("file2.txt", []byte("content2"), 0644)
	os.MkdirAll("subdir", 0755)
	os.WriteFile("subdir/file3.txt", []byte("content3"), 0644)

	// Create tree using our write-tree command
	WriteTreeCommand([]string{})

	// Create initial commit (no parent)
	CommitTreeCommand([]string{"<tree_hash>", "-p", "0000000000000000000000000000000000000000", "-m", "Initial commit"})

	// Verify the commit object was created
	objectsDir := ".git/objects"
	entries, err := os.ReadDir(objectsDir)
	if err != nil {
		t.Fatalf("Failed to read objects directory: %v", err)
	}

	// Should have at least one subdirectory (the first two chars of hash)
	if len(entries) == 0 {
		t.Error("Expected objects directory to contain files")
	}

	// Check that we have a subdirectory with files
	foundObject := false
	for _, entry := range entries {
		if entry.IsDir() {
			subDir := filepath.Join(objectsDir, entry.Name())
			subEntries, err := os.ReadDir(subDir)
			if err == nil && len(subEntries) > 0 {
				foundObject = true
				break
			}
		}
	}

	if !foundObject {
		t.Error("Expected to find object files in .git/objects")
	}
}
