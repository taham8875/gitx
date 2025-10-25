package object

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"fmt"
	"io"
	"os"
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

// WriteBlob writes the given content as a blob object and writes it in .git/objects
// Returns the SHA-1 hash of the blob
func WriteBlob(content string) (string, error) {
	// Create the blob header "blob <size>\0<content>"

	header := []byte("blob ")
	header = append(header, []byte(fmt.Sprintf("%d", len(content)))...)
	header = append(header, 0) // null byte
	header = append(header, []byte(content)...)

	// compute SHA-1 hash of the uncompressed blob
	hash := sha1.Sum(header)
	hashStr := fmt.Sprintf("%x", hash)

	// compress the content with zlib
	compressed, err := CompressData(header)
	if err != nil {
		return "", fmt.Errorf("could not compress blob data: %w", err)
	}

	// create the .git/objects directory structure
	objectDir := ".git/objects/" + hashStr[:2]
	if err := os.MkdirAll(objectDir, 0755); err != nil {
		return "", fmt.Errorf("could not create object directory: %w", err)
	}

	// write the compressed blob to the appropriate file
	objectPath := objectDir + "/" + hashStr[2:]
	if err := os.WriteFile(objectPath, compressed, 0644); err != nil {
		return "", fmt.Errorf("could not write blob file: %w", err)
	}
	return hashStr, nil
}

// Helper function to compress data using actual zlib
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
