package commands

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHashObjectCommand(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	originalDir, _ := os.Getwd()

	// Change to temp directory
	os.Chdir(tempDir)
	defer os.Chdir(originalDir)

	// Initialize git repository
	InitCommand([]string{})

	// Create a test file
	testContent := "hello world"
	testFile := "test.txt"
	err := os.WriteFile(testFile, []byte(testContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test hash-object command
	HashObjectCommand([]string{"-w", testFile})

	// Verify the object was created (we can't easily test stdout in unit tests)
	// But we can verify the .git/objects directory has files
	objectsDir := ".git/objects"
	entries, err := os.ReadDir(objectsDir)
	if err != nil {
		t.Fatalf("Failed to read objects directory: %v", err)
	}

	// Should have at least one subdirectory (the first two chars of hash)
	if len(entries) == 0 {
		t.Error("Expected objects directory to contain files")
	}

	// Check that we have a subdirectory with files
	foundObject := false
	for _, entry := range entries {
		if entry.IsDir() {
			subDir := filepath.Join(objectsDir, entry.Name())
			subEntries, err := os.ReadDir(subDir)
			if err == nil && len(subEntries) > 0 {
				foundObject = true
				break
			}
		}
	}

	if !foundObject {
		t.Error("Expected to find object files in .git/objects")
	}
}
