package object

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWriteCommit(t *testing.T) {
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
	os.WriteFile("test.txt", []byte("hello world"), 0644)

	// Add files to git and create tree
	addCmd := exec.Command("git", "add", ".")
	err = addCmd.Run()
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

	// Test WriteCommit function
	parentHash := "0000000000000000000000000000000000000000"
	message := "Test commit message"

	commitHash, err := WriteCommit(treeHash, parentHash, message)
	if err != nil {
		t.Fatalf("WriteCommit failed: %v", err)
	}

	// Verify the commit object was created
	objectPath := filepath.Join(".git", "objects", commitHash[:2], commitHash[2:])
	if _, err := os.Stat(objectPath); os.IsNotExist(err) {
		t.Errorf("Commit object file not found at %s", objectPath)
	}

	// Verify the commit hash is 40 characters
	if len(commitHash) != 40 {
		t.Errorf("Expected 40-character hash, got %d characters: %s", len(commitHash), commitHash)
	}
}

func TestWriteCommitWithParent(t *testing.T) {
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
	os.WriteFile("test.txt", []byte("hello world"), 0644)

	// Add files to git and create tree
	addCmd := exec.Command("git", "add", ".")
	err = addCmd.Run()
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
	parentHash := string(commitOutput[:40]) // Remove newline

	// Test WriteCommit function with parent
	message := "Second commit message"

	commitHash, err := WriteCommit(treeHash, parentHash, message)
	if err != nil {
		t.Fatalf("WriteCommit failed: %v", err)
	}

	// Verify the commit object was created
	objectPath := filepath.Join(".git", "objects", commitHash[:2], commitHash[2:])
	if _, err := os.Stat(objectPath); os.IsNotExist(err) {
		t.Errorf("Commit object file not found at %s", objectPath)
	}

	// Verify the commit hash is 40 characters
	if len(commitHash) != 40 {
		t.Errorf("Expected 40-character hash, got %d characters: %s", len(commitHash), commitHash)
	}
}

func TestWriteCommitEmptyMessage(t *testing.T) {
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
	os.WriteFile("test.txt", []byte("hello world"), 0644)

	// Add files to git and create tree
	addCmd := exec.Command("git", "add", ".")
	err = addCmd.Run()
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

	// Test WriteCommit function with empty message
	parentHash := "0000000000000000000000000000000000000000"
	message := ""

	commitHash, err := WriteCommit(treeHash, parentHash, message)
	if err != nil {
		t.Fatalf("WriteCommit failed: %v", err)
	}

	// Verify the commit object was created
	objectPath := filepath.Join(".git", "objects", commitHash[:2], commitHash[2:])
	if _, err := os.Stat(objectPath); os.IsNotExist(err) {
		t.Errorf("Commit object file not found at %s", objectPath)
	}

	// Verify the commit hash is 40 characters
	if len(commitHash) != 40 {
		t.Errorf("Expected 40-character hash, got %d characters: %s", len(commitHash), commitHash)
	}
}

func TestWriteCommitLongMessage(t *testing.T) {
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
	os.WriteFile("test.txt", []byte("hello world"), 0644)

	// Add files to git and create tree
	addCmd := exec.Command("git", "add", ".")
	err = addCmd.Run()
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

	// Test WriteCommit function with long message
	parentHash := "0000000000000000000000000000000000000000"
	message := "This is a very long commit message that contains multiple lines and should test the commit object creation with a substantial amount of text to ensure proper handling of longer commit messages."

	commitHash, err := WriteCommit(treeHash, parentHash, message)
	if err != nil {
		t.Fatalf("WriteCommit failed: %v", err)
	}

	// Verify the commit object was created
	objectPath := filepath.Join(".git", "objects", commitHash[:2], commitHash[2:])
	if _, err := os.Stat(objectPath); os.IsNotExist(err) {
		t.Errorf("Commit object file not found at %s", objectPath)
	}

	// Verify the commit hash is 40 characters
	if len(commitHash) != 40 {
		t.Errorf("Expected 40-character hash, got %d characters: %s", len(commitHash), commitHash)
	}
}
