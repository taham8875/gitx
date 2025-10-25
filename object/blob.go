package object

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func ReadBlob(hash string) (string, error) {
	// construct the path to the blob file
	objectPath := ".git/objects/" + hash[:2] + "/" + hash[2:]

	// read the file content
	file, err := os.Open(objectPath)
	if err != nil {
		return "", fmt.Errorf("could not open blob file: %w", err)
	}

	defer file.Close()

	// decompress the file content, it is originally compressed via zlib
	zlibReader, err := zlib.NewReader(file)
	if err != nil {
		return "", fmt.Errorf("could not create zlib reader: %w", err)
	}
	defer zlibReader.Close()

	decompressedContent, err := io.ReadAll(zlibReader)
	if err != nil {
		return "", fmt.Errorf("could not read decompressed content: %w", err)
	}

	content := string(decompressedContent)

	// The format of the blob content is: "blob <size>\0<actual content>"
	// so we need to split it at the first null byte

	nullByteIndex := strings.Index(content, "\x00")
	if nullByteIndex == -1 {
		return "", fmt.Errorf("invalid blob format")
	}

	return content[nullByteIndex+1:], nil

}

// WriteBlob writes a blob object to the .git/objects directory and returns its hash
func WriteBlob(content string) (string, error) {
	// Create the blob content in the format: "blob <size>\0<content>"
	blobContent := fmt.Sprintf("blob %d\x00%s", len(content), content)

	// Calculate SHA-1 hash of the blob content
	hash := sha1.Sum([]byte(blobContent))
	hashStr := fmt.Sprintf("%x", hash)

	// Create the object directory structure
	objectDir := filepath.Join(".git", "objects", hashStr[:2])
	err := os.MkdirAll(objectDir, 0755)
	if err != nil {
		return "", fmt.Errorf("could not create object directory: %w", err)
	}

	// Create the object file path
	objectPath := filepath.Join(objectDir, hashStr[2:])

	// Compress the blob content using zlib
	compressedData, err := CompressData([]byte(blobContent))
	if err != nil {
		return "", fmt.Errorf("could not compress blob data: %w", err)
	}

	// Write the compressed data to the object file
	err = os.WriteFile(objectPath, compressedData, 0644)
	if err != nil {
		return "", fmt.Errorf("could not write blob file: %w", err)
	}

	return hashStr, nil
}

// CompressData compresses data using zlib
func CompressData(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer := zlib.NewWriter(&buf)
	_, err := writer.Write(data)
	if err != nil {
		return nil, err
	}
	err = writer.Close()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
