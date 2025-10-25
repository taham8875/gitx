package commands

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCatFileCommand(t *testing.T) {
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

	// Test data
	testContent := "hello world"

	// Create a blob file using git hash-object
	blobHash, err := createTestBlobWithGit(testContent)
	if err != nil {
		t.Fatalf("Failed to create blob with git: %v", err)
	}

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Run cat-file command
	CatFileCommand([]string{"-p", blobHash})

	// Restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Read captured output
	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	if output != testContent {
		t.Errorf("Expected output %q, got %q", testContent, output)
	}
}

// Helper function to create a blob using git and return the hash
func createTestBlobWithGit(content string) (string, error) {
	// Create a temporary file with the content
	tempFile := "test_cat_file.txt"
	err := os.WriteFile(tempFile, []byte(content), 0644)
	if err != nil {
		return "", err
	}
	defer os.Remove(tempFile) // Clean up temp file

	// Use git hash-object -w to create the blob and get the hash
	cmd := exec.Command("git", "hash-object", "-w", tempFile)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	// Return the hash (trim newline)
	hash := string(bytes.TrimSpace(output))
	return hash, nil
}

// Helper function to create properly formatted blob data for testing using git
func createTestBlobData(content string) ([]byte, error) {
	// Create a temporary file with the content
	tempFile := "test_cat_file.txt"
	os.WriteFile(tempFile, []byte(content), 0644)
	defer os.Remove(tempFile) // Clean up temp file

	// Use git hash-object -w to create the blob and get the hash
	cmd := exec.Command("git", "hash-object", "-w", tempFile)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git hash-object failed: %w", err)
	}

	// Read the created blob file
	hash := string(bytes.TrimSpace(output))
	blobPath := filepath.Join(".git/objects", hash[:2], hash[2:])
	blobData, err := os.ReadFile(blobPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read created blob: %w", err)
	}

	return blobData, nil
}
