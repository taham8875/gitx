package commands

import (
	"os"
	"testing"
)

func TestInitCommand(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Run init command
	InitCommand([]string{})

	// Check if .git directory was created
	if _, err := os.Stat(".git"); os.IsNotExist(err) {
		t.Error("Expected .git directory to be created")
	}

	// Check if .git/objects directory was created
	if _, err := os.Stat(".git/objects"); os.IsNotExist(err) {
		t.Error("Expected .git/objects directory to be created")
	}

	// Check if .git/refs directory was created
	if _, err := os.Stat(".git/refs"); os.IsNotExist(err) {
		t.Error("Expected .git/refs directory to be created")
	}

	// Check if .git/HEAD file was created with correct content
	headFile := ".git/HEAD"
	if _, err := os.Stat(headFile); os.IsNotExist(err) {
		t.Error("Expected .git/HEAD file to be created")
	}

	// Read and verify HEAD file content
	content, err := os.ReadFile(headFile)
	if err != nil {
		t.Errorf("Error reading HEAD file: %v", err)
	}

	expectedContent := "ref: refs/heads/main\n"
	if string(content) != expectedContent {
		t.Errorf("Expected HEAD content to be %q, got %q", expectedContent, string(content))
	}
}

func TestInitCommandWithExistingGit(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Create .git directory first
	os.MkdirAll(".git", 0755)

	// Run init command - should not fail
	InitCommand([]string{})

	// Verify directories still exist
	if _, err := os.Stat(".git"); os.IsNotExist(err) {
		t.Error("Expected .git directory to still exist")
	}
}
