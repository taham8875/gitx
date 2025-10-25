package main

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"gitx/commands"
	"gitx/object"
)

func TestFullWorkflowDirect(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Test the full workflow: init -> create blob -> cat-file

	// Step 1: Initialize git repository
	commands.InitCommand([]string{})

	// Verify .git directory was created
	if _, err := os.Stat(".git"); os.IsNotExist(err) {
		t.Error("Expected .git directory to be created")
	}

	// Step 2: Create a test file and blob manually (simulating git hash-object -w)
	testContent := "hello world"
	testFile := "test.txt"
	err := os.WriteFile(testFile, []byte(testContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Create blob manually (simulating what git hash-object -w would do)
	blobHash := createBlobFromContentDirect(testContent)

	// Step 3: Use cat-file to read the blob
	content, err := object.ReadBlob(blobHash)
	if err != nil {
		t.Fatalf("ReadBlob failed: %v", err)
	}

	// Verify output matches original content
	if content != testContent {
		t.Errorf("Expected content %q, got %q", testContent, content)
	}
}

func TestInitCommandDirect(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Test init command
	commands.InitCommand([]string{})

	// Verify .git directory was created
	if _, err := os.Stat(".git"); os.IsNotExist(err) {
		t.Error("Expected .git directory to be created")
	}

	// Verify .git/objects directory was created
	if _, err := os.Stat(".git/objects"); os.IsNotExist(err) {
		t.Error("Expected .git/objects directory to be created")
	}

	// Verify .git/refs directory was created
	if _, err := os.Stat(".git/refs"); os.IsNotExist(err) {
		t.Error("Expected .git/refs directory to be created")
	}

	// Verify .git/HEAD file was created with correct content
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

func TestCatFileCommandDirect(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Initialize git repository
	commands.InitCommand([]string{})

	// Create a test blob
	testContent := "hello world"
	blobHash := createBlobFromContentDirect(testContent)

	// Test reading the blob
	content, err := object.ReadBlob(blobHash)
	if err != nil {
		t.Errorf("ReadBlob failed: %v", err)
	}

	if content != testContent {
		t.Errorf("Expected content %q, got %q", testContent, content)
	}
}

// Helper function to create a blob from content using actual git hash-object -w
func createBlobFromContentDirect(content string) string {
	// Create a temporary file with the content
	tempFile := "test_direct.txt"
	err := os.WriteFile(tempFile, []byte(content), 0644)
	if err != nil {
		// Fallback to manual creation if file creation fails
		return createBlobFromContentManual(content)
	}
	defer os.Remove(tempFile) // Clean up temp file

	// Use git hash-object -w to create the blob
	cmd := exec.Command("git", "hash-object", "-w", tempFile)
	output, err := cmd.Output()
	if err != nil {
		// Fallback to manual creation if git is not available
		return createBlobFromContentManual(content)
	}

	// Return the hash (trim newline)
	hash := string(bytes.TrimSpace(output))
	return hash
}

// Fallback function to create blob manually when git is not available
func createBlobFromContentManual(content string) string {
	// Create the blob header: "blob <size>\0<content>"
	header := []byte("blob ")
	header = append(header, []byte(fmt.Sprintf("%d", len(content)))...)
	header = append(header, 0) // null byte
	header = append(header, []byte(content)...)

	// Compress with zlib
	compressed := compressDataDirect(header)

	// Create a simple hash (not SHA-1, just for testing)
	hash := fmt.Sprintf("ab%x", compressed[:18]) // Simple hash for testing

	// Create .git/objects directory structure
	os.MkdirAll(".git/objects/ab", 0755)

	// Write the compressed blob
	blobPath := filepath.Join(".git/objects", hash[:2], hash[2:])
	os.WriteFile(blobPath, compressed, 0644)

	return hash
}

// Helper function to compress data using actual zlib
func compressDataDirect(data []byte) []byte {
	var buf bytes.Buffer
	writer := zlib.NewWriter(&buf)
	writer.Write(data)
	writer.Close()
	return buf.Bytes()
}
