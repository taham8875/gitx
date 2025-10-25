package commands

import (
	"bytes"
	"compress/zlib"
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

	// Create .git/objects directory structure
	os.MkdirAll(".git/objects/ab", 0755)

	// Test data
	testContent := "hello world"
	blobHash := "ab12345678901234567890123456789012345678"

	// Create a blob file manually
	blobData := createTestBlobData(testContent)
	blobPath := filepath.Join(".git/objects", blobHash[:2], blobHash[2:])

	err := os.WriteFile(blobPath, blobData, 0644)
	if err != nil {
		t.Fatalf("Failed to create test blob file: %v", err)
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

func TestCatFileCommandInvalidArgs(t *testing.T) {
	// Test with insufficient arguments
	// This will call os.Exit(1), so we can't easily test it in a unit test
	// The behavior is tested in the integration tests
	t.Skip("Skipping test that calls os.Exit(1)")
}

func TestCatFileCommandInvalidFlag(t *testing.T) {
	// Test with invalid flag
	// This will call os.Exit(1), so we can't easily test it in a unit test
	// The behavior is tested in the integration tests
	t.Skip("Skipping test that calls os.Exit(1)")
}

func TestCatFileCommandNonExistentBlob(t *testing.T) {
	// Test with non-existent blob
	// This will call os.Exit(1), so we can't easily test it in a unit test
	// The behavior is tested in the integration tests
	t.Skip("Skipping test that calls os.Exit(1)")
}

// Helper function to create properly formatted blob data for testing using git
func createTestBlobData(content string) []byte {
	// Create a temporary file with the content
	tempFile := "test_cat_file.txt"
	os.WriteFile(tempFile, []byte(content), 0644)
	defer os.Remove(tempFile) // Clean up temp file

	// Use git hash-object -w to create the blob and get the hash
	cmd := exec.Command("git", "hash-object", "-w", tempFile)
	output, err := cmd.Output()
	if err != nil {
		// Fallback to manual creation if git is not available
		return createTestBlobDataManual(content)
	}

	// Read the created blob file
	hash := string(bytes.TrimSpace(output))
	blobPath := filepath.Join(".git/objects", hash[:2], hash[2:])
	blobData, err := os.ReadFile(blobPath)
	if err != nil {
		// Fallback to manual creation if reading fails
		return createTestBlobDataManual(content)
	}

	return blobData
}

// Fallback function to create blob data manually when git is not available
func createTestBlobDataManual(content string) []byte {
	// Create the blob header: "blob <size>\0<content>"
	header := []byte("blob ")
	header = append(header, []byte(fmt.Sprintf("%d", len(content)))...)
	header = append(header, 0) // null byte
	header = append(header, []byte(content)...)

	// Compress with zlib
	return compressTestData(header)
}

// Helper function to compress data using actual zlib
func compressTestData(data []byte) []byte {
	var buf bytes.Buffer
	writer := zlib.NewWriter(&buf)
	writer.Write(data)
	writer.Close()
	return buf.Bytes()
}
