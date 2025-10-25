package commands

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestLsTreeCommand(t *testing.T) {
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
	os.MkdirAll("dir2", 0755)

	os.WriteFile("file1", []byte("content1"), 0644)
	os.WriteFile("dir1/file_in_dir_1", []byte("content2"), 0644)
	os.WriteFile("dir1/file_in_dir_2", []byte("content3"), 0644)
	os.WriteFile("dir2/file_in_dir_3", []byte("content4"), 0644)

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

	// Test ls-tree --name-only command
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	LsTreeCommand([]string{"--name-only", treeHash})

	// Restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Read captured output
	var buf bytes.Buffer
	buf.ReadFrom(r)
	output = buf.Bytes()

	// Verify output contains expected files/directories
	outputStr := string(output)
	expected := []string{"dir1", "dir2", "file1"}

	for _, expectedItem := range expected {
		if !strings.Contains(outputStr, expectedItem) {
			t.Errorf("Expected output to contain %s, got: %s", expectedItem, outputStr)
		}
	}
}
