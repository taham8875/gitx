package main

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

// Helper function to compress data using actual zlib
func compressDataHelper(data []byte) []byte {
	var buf bytes.Buffer
	writer := zlib.NewWriter(&buf)
	writer.Write(data)
	writer.Close()
	return buf.Bytes()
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

// CreateTestBlobData creates a test blob with proper formatting using git
func CreateTestBlobData(content string) *TestBlobData {
	// Create a temporary file with the content
	tempFile := "test_blob_data.txt"
	os.WriteFile(tempFile, []byte(content), 0644)
	defer os.Remove(tempFile) // Clean up temp file

	// Use git hash-object -w to create the blob
	cmd := exec.Command("git", "hash-object", "-w", tempFile)
	output, err := cmd.Output()
	if err != nil {
		// Fallback to manual creation if git is not available
		return createTestBlobDataManual(content)
	}

	// Get the hash (trim newline)
	hash := string(bytes.TrimSpace(output))

	// Construct the blob path
	blobPath := filepath.Join(".git/objects", hash[:2], hash[2:])

	return &TestBlobData{
		Content: content,
		Hash:    hash,
		Path:    blobPath,
	}
}

// createTestBlobDataManual creates a test blob manually (fallback when git is not available)
func createTestBlobDataManual(content string) *TestBlobData {
	// Create the blob header: "blob <size>\0<content>"
	header := []byte("blob ")
	header = append(header, []byte(fmt.Sprintf("%d", len(content)))...)
	header = append(header, 0) // null byte
	header = append(header, []byte(content)...)

	// Compress with zlib
	compressed := compressDataHelper(header)

	// Create a simple hash (not SHA-1, just for testing)
	hash := fmt.Sprintf("ab%x", compressed[:18]) // Simple hash for testing

	// Create .git/objects directory structure
	os.MkdirAll(".git/objects/ab", 0755)

	// Write the compressed blob
	blobPath := filepath.Join(".git/objects", hash[:2], hash[2:])
	os.WriteFile(blobPath, compressed, 0644)

	return &TestBlobData{
		Content: content,
		Hash:    hash,
		Path:    blobPath,
	}
}
