package object

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestReadBlob(t *testing.T) {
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
	blobHash, err := createBlobWithGit(testContent)
	if err != nil {
		t.Fatalf("Failed to create blob with git: %v", err)
	}

	// Test reading the blob
	content, err := ReadBlob(blobHash)
	if err != nil {
		t.Errorf("ReadBlob failed: %v", err)
	}

	if content != testContent {
		t.Errorf("Expected content %q, got %q", testContent, content)
	}
}

func TestReadBlobNonExistent(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Test reading non-existent blob
	_, err := ReadBlob("nonexistent123456789012345678901234567890")
	if err == nil {
		t.Error("Expected error for non-existent blob")
	}
}

func TestReadBlobInvalidFormat(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Create .git/objects directory structure
	os.MkdirAll(".git/objects/ab", 0755)

	blobHash := "ab12345678901234567890123456789012345678"
	blobPath := filepath.Join(".git/objects", blobHash[:2], blobHash[2:])

	// Create invalid blob data (no null byte)
	invalidData := []byte("invalid blob data without null byte")
	err := os.WriteFile(blobPath, invalidData, 0644)
	if err != nil {
		t.Fatalf("Failed to create test blob file: %v", err)
	}

	// Test reading the invalid blob
	_, err = ReadBlob(blobHash)
	if err == nil {
		t.Error("Expected error for invalid blob format")
	}
}

func TestReadBlobEmptyContent(t *testing.T) {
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

	// Create a blob with empty content using git
	blobHash, err := createBlobWithGit("")
	if err != nil {
		t.Fatalf("Failed to create blob with git: %v", err)
	}

	// Test reading the empty blob
	content, err := ReadBlob(blobHash)
	if err != nil {
		t.Errorf("ReadBlob failed: %v", err)
	}

	if content != "" {
		t.Errorf("Expected empty content, got %q", content)
	}
}

// Helper function to create a blob using git and return the hash
func createBlobWithGit(content string) (string, error) {
	// Create a temporary file with the content
	tempFile := "test_blob.txt"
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

// Helper function to create properly formatted blob data using git
func createBlobData(content string) ([]byte, error) {
	// Create a temporary file with the content
	tempFile := "test_blob.txt"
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

func TestWriteBlob(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Create .git/objects directory
	os.MkdirAll(".git/objects", 0755)

	// Test writing a blob
	content := "hello world"
	hash, err := WriteBlob(content)
	if err != nil {
		t.Errorf("WriteBlob failed: %v", err)
	}

	// Verify hash is 40 characters
	if len(hash) != 40 {
		t.Errorf("Expected hash length 40, got %d", len(hash))
	}

	// Verify the object file was created
	objectPath := filepath.Join(".git/objects", hash[:2], hash[2:])
	if _, err := os.Stat(objectPath); os.IsNotExist(err) {
		t.Error("Expected object file to be created")
	}

	// Verify we can read the blob back
	readContent, err := ReadBlob(hash)
	if err != nil {
		t.Errorf("Failed to read blob back: %v", err)
	}

	if readContent != content {
		t.Errorf("Expected content %q, got %q", content, readContent)
	}
}

func TestWriteBlobEmptyContent(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Create .git/objects directory
	os.MkdirAll(".git/objects", 0755)

	// Test writing an empty blob
	content := ""
	hash, err := WriteBlob(content)
	if err != nil {
		t.Errorf("WriteBlob failed: %v", err)
	}

	// Verify hash is 40 characters
	if len(hash) != 40 {
		t.Errorf("Expected hash length 40, got %d", len(hash))
	}

	// Verify we can read the blob back
	readContent, err := ReadBlob(hash)
	if err != nil {
		t.Errorf("Failed to read blob back: %v", err)
	}

	if readContent != content {
		t.Errorf("Expected content %q, got %q", content, readContent)
	}
}

func TestWriteBlobConsistency(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Create .git/objects directory
	os.MkdirAll(".git/objects", 0755)

	// Test that the same content produces the same hash
	content := "test content"
	hash1, err1 := WriteBlob(content)
	hash2, err2 := WriteBlob(content)

	if err1 != nil {
		t.Errorf("First WriteBlob failed: %v", err1)
	}
	if err2 != nil {
		t.Errorf("Second WriteBlob failed: %v", err2)
	}

	if hash1 != hash2 {
		t.Errorf("Expected same hash for same content, got %s and %s", hash1, hash2)
	}
}
