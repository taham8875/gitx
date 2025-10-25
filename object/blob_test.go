package object

import (
	"bytes"
	"compress/zlib"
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

	// Create .git/objects directory structure
	os.MkdirAll(".git/objects/ab", 0755)

	// Test data
	testContent := "hello world"
	blobHash := "ab12345678901234567890123456789012345678"

	// Create a blob file manually
	blobData := createBlobData(testContent)
	blobPath := filepath.Join(".git/objects", blobHash[:2], blobHash[2:])

	err := os.WriteFile(blobPath, blobData, 0644)
	if err != nil {
		t.Fatalf("Failed to create test blob file: %v", err)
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

	// Create .git/objects directory structure
	os.MkdirAll(".git/objects/ab", 0755)

	blobHash := "ab12345678901234567890123456789012345678"

	// Create a blob with empty content
	blobData := createBlobData("")
	blobPath := filepath.Join(".git/objects", blobHash[:2], blobHash[2:])

	err := os.WriteFile(blobPath, blobData, 0644)
	if err != nil {
		t.Fatalf("Failed to create test blob file: %v", err)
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

// Helper function to create properly formatted blob data using git
func createBlobData(content string) []byte {
	// Create a temporary file with the content
	tempFile := "test_blob.txt"
	os.WriteFile(tempFile, []byte(content), 0644)
	defer os.Remove(tempFile) // Clean up temp file

	// Use git hash-object -w to create the blob and get the hash
	cmd := exec.Command("git", "hash-object", "-w", tempFile)
	output, err := cmd.Output()
	if err != nil {
		// Fallback to manual creation if git is not available
		return createBlobDataManual(content)
	}

	// Read the created blob file
	hash := string(bytes.TrimSpace(output))
	blobPath := filepath.Join(".git/objects", hash[:2], hash[2:])
	blobData, err := os.ReadFile(blobPath)
	if err != nil {
		// Fallback to manual creation if reading fails
		return createBlobDataManual(content)
	}

	return blobData
}

// Fallback function to create blob data manually when git is not available
func createBlobDataManual(content string) []byte {
	// Create the blob header: "blob <size>\0<content>"
	header := []byte("blob ")
	header = append(header, []byte(fmt.Sprintf("%d", len(content)))...)
	header = append(header, 0) // null byte
	header = append(header, []byte(content)...)

	// Compress with zlib
	return compressData(header)
}

// Helper function to compress data using actual zlib
func compressData(data []byte) []byte {
	var buf bytes.Buffer
	writer := zlib.NewWriter(&buf)
	writer.Write(data)
	writer.Close()
	return buf.Bytes()
}
