package object

import (
	"compress/zlib"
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
