package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
)

// TestHelper provides utility functions for testing
type TestHelper struct {
	TempDir     string
	OriginalDir string
}

// NewTestHelper creates a new test helper with temporary directory setup
func NewTestHelper() *TestHelper {
	tempDir := os.TempDir()
	originalDir, _ := os.Getwd()

	return &TestHelper{
		TempDir:     tempDir,
		OriginalDir: originalDir,
	}
}

// SetupTestEnvironment sets up a temporary test environment
func (th *TestHelper) SetupTestEnvironment() error {
	// Change to temp directory
	return os.Chdir(th.TempDir)
}

// CleanupTestEnvironment restores the original directory
func (th *TestHelper) CleanupTestEnvironment() {
	os.Chdir(th.OriginalDir)
}

// CreateTestBlob creates a test blob with the given content and returns its hash
// Uses actual git hash-object -w command to create the blob
func (th *TestHelper) CreateTestBlob(content string) (string, error) {
	// Create a temporary file with the content
	tempFile := "test_blob.txt"
	err := os.WriteFile(tempFile, []byte(content), 0644)
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tempFile) // Clean up temp file

	// Use git hash-object -w to create the blob
	cmd := exec.Command("git", "hash-object", "-w", tempFile)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git hash-object failed: %w", err)
	}

	// Return the hash (trim newline)
	hash := string(bytes.TrimSpace(output))
	return hash, nil
}

// CreateTestGitRepo creates a minimal git repository for testing
func (th *TestHelper) CreateTestGitRepo() error {
	// Create .git directory structure
	dirs := []string{".git", ".git/objects", ".git/refs"}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	// Create HEAD file
	headFileContents := []byte("ref: refs/heads/main\n")
	return os.WriteFile(".git/HEAD", headFileContents, 0644)
}

// CreateTestFile creates a test file with the given content
func (th *TestHelper) CreateTestFile(filename, content string) error {
	return os.WriteFile(filename, []byte(content), 0644)
}

// ReadTestFile reads the content of a test file
func (th *TestHelper) ReadTestFile(filename string) (string, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// FileExists checks if a file exists
func (th *TestHelper) FileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// DirectoryExists checks if a directory exists
func (th *TestHelper) DirectoryExists(path string) bool {
	info, err := os.Stat(path)
	return !os.IsNotExist(err) && info.IsDir()
}

// TestData provides common test data for Git operations
type TestData struct {
	SimpleContent    string
	MultiLineContent string
	EmptyContent     string
	BinaryContent    []byte
}

// GetTestData returns common test data
func GetTestData() *TestData {
	return &TestData{
		SimpleContent:    "hello world",
		MultiLineContent: "line 1\nline 2\nline 3",
		EmptyContent:     "",
		BinaryContent:    []byte{0x00, 0x01, 0x02, 0x03, 0xFF, 0xFE, 0xFD},
	}
}

// TestBlobData represents a blob for testing
type TestBlobData struct {
	Content string
	Hash    string
	Path    string
}
