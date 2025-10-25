package object

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type PackfileObject struct {
	Type    int    // Object type: 1=commit, 2=tree, 3=blob, 7=REF_DELTA
	Size    int64  // Uncompressed size
	Data    []byte // Object data
	BaseSHA string // For REF_DELTA objects
}

func UnpackPackfile(packfileData []byte) error {
	reader := bytes.NewReader(packfileData)

	// Parse packfile header
	header, err := parsePackfileHeader(reader)
	if err != nil {
		return fmt.Errorf("failed to parse packfile header: %v", err)
	}

	// Parse all objects
	objects := make([]PackfileObject, 0, header.ObjectCount)
	for i := 0; i < int(header.ObjectCount); i++ {
		obj, err := parsePackfileObject(reader)
		if err != nil {
			return fmt.Errorf("failed to parse object %d: %v", i, err)
		}
		objects = append(objects, obj)
	}

	// Process objects (handle dependencies)
	return processObjects(objects)
}

type PackfileHeader struct {
	Signature   string
	Version     int
	ObjectCount int
}

func parsePackfileHeader(reader *bytes.Reader) (*PackfileHeader, error) {
	// Read signature (4 bytes)
	signature := make([]byte, 4)
	_, err := io.ReadFull(reader, signature)
	if err != nil {
		return nil, err
	}
	if string(signature) != "PACK" {
		return nil, fmt.Errorf("invalid packfile signature: %s", signature)
	}

	// Read version (4 bytes, big-endian)
	versionBytes := make([]byte, 4)
	_, err = io.ReadFull(reader, versionBytes)
	if err != nil {
		return nil, err
	}
	version := int(binary.BigEndian.Uint32(versionBytes))

	// Read object count (4 bytes, big-endian)
	countBytes := make([]byte, 4)
	_, err = io.ReadFull(reader, countBytes)
	if err != nil {
		return nil, err
	}

	objectCount := int(binary.BigEndian.Uint32(countBytes))

	return &PackfileHeader{
		Signature:   string(signature),
		Version:     version,
		ObjectCount: objectCount,
	}, nil
}

func parsePackfileObject(reader *bytes.Reader) (PackfileObject, error) {
	var obj PackfileObject

	// Read first byte to get type and size start
	firstByte, err := reader.ReadByte()
	if err != nil {
		return obj, err
	}

	// Extract type (bits 4-7)
	obj.Type = int((firstByte >> 4) & 0x07)

	// Extract size start (bits 0-3)
	size := int64(firstByte & 0x0F)

	// Read additional size bytes if needed
	shift := 4
	for (firstByte & 0x80) != 0 {
		nextByte, err := reader.ReadByte()
		if err != nil {
			return obj, err
		}
		size |= int64(nextByte&0x7F) << shift
		shift += 7
		firstByte = nextByte
	}

	obj.Size = size

	// Handle different object types
	switch obj.Type {
	case 1, 2, 3: // commit, tree, blob
		return parseUndeltifiedObject(reader, obj)
	case 7: // REF_DELTA
		return parseRefDeltaObject(reader, obj)
	default:
		return obj, fmt.Errorf("unsupported object type: %d", obj.Type)
	}
}

func parseUndeltifiedObject(reader *bytes.Reader, obj PackfileObject) (PackfileObject, error) {
	// Decompress zlib data
	zlibReader, err := zlib.NewReader(reader)
	if err != nil {
		return obj, fmt.Errorf("failed to create zlib reader: %v", err)
	}
	defer zlibReader.Close()

	data, err := io.ReadAll(zlibReader)
	if err != nil {
		return obj, fmt.Errorf("failed to decompress data: %v", err)
	}

	obj.Data = data
	return obj, nil
}

func parseRefDeltaObject(reader *bytes.Reader, obj PackfileObject) (PackfileObject, error) {
	// Read base object SHA (20 bytes)
	baseSHABytes := make([]byte, 20)
	_, err := io.ReadFull(reader, baseSHABytes)
	if err != nil {
		return obj, fmt.Errorf("failed to read base SHA: %v", err)
	}
	obj.BaseSHA = hex.EncodeToString(baseSHABytes)

	// Decompress delta data
	zlibReader, err := zlib.NewReader(reader)
	if err != nil {
		return obj, fmt.Errorf("failed to create zlib reader for delta: %v", err)
	}
	defer zlibReader.Close()

	deltaData, err := io.ReadAll(zlibReader)
	if err != nil {
		return obj, fmt.Errorf("failed to decompress delta data: %v", err)
	}

	obj.Data = deltaData
	return obj, nil
}

func processObjects(objects []PackfileObject) error {
	// First pass: process undeltified objects
	for _, obj := range objects {
		if obj.Type != 7 { // Not REF_DELTA
			if err := storeObject(obj); err != nil {
				return fmt.Errorf("failed to store object: %v", err)
			}
		}
	}

	// Second pass: process REF_DELTA objects
	for _, obj := range objects {
		if obj.Type == 7 { // REF_DELTA
			if err := processRefDelta(obj); err != nil {
				return fmt.Errorf("failed to process REF_DELTA: %v", err)
			}
		}
	}

	return nil
}

func storeObject(obj PackfileObject) error {
	// For packfile objects, the data is just the raw content without the "type size\0" header
	// The type is determined from the object type field
	var objType string
	switch obj.Type {
	case 1:
		objType = "commit"
	case 2:
		objType = "tree"
	case 3:
		objType = "blob"
	default:
		return fmt.Errorf("unsupported object type: %d", obj.Type)
	}

	// Create the full object data with header
	fullData := []byte(fmt.Sprintf("%s %d\x00", objType, len(obj.Data)))
	fullData = append(fullData, obj.Data...)

	// Store based on type
	var err error
	switch objType {
	case "blob":
		_, err = WriteBlob(string(obj.Data))
	case "tree":
		_, err = writeTreeFromData(fullData)
	case "commit":
		_, err = writeCommitFromData(fullData)
	default:
		return fmt.Errorf("unknown object type: %s", objType)
	}

	return err
}

func processRefDelta(obj PackfileObject) error {
	// Read base object
	baseData, err := readObjectData(obj.BaseSHA)
	if err != nil {
		return fmt.Errorf("failed to read base object %s: %v", obj.BaseSHA, err)
	}

	// Parse base object to get just the content (without header)
	objType, baseContent, err := parseObjectContent(baseData)
	if err != nil {
		return fmt.Errorf("failed to parse base object: %v", err)
	}

	// Apply delta to the base content
	reconstructedContent, err := applyDelta(baseContent, obj.Data)
	if err != nil {
		return fmt.Errorf("failed to apply delta: %v", err)
	}

	// Create full object data with header
	fullData := []byte(fmt.Sprintf("%s %d\x00", objType, len(reconstructedContent)))
	fullData = append(fullData, reconstructedContent...)

	// Store reconstructed object
	switch objType {
	case "blob":
		_, err = WriteBlob(string(reconstructedContent))
	case "tree":
		_, err = writeTreeFromData(fullData)
	case "commit":
		_, err = writeCommitFromData(fullData)
	default:
		return fmt.Errorf("unknown reconstructed object type: %s", objType)
	}

	return err
}

func applyDelta(baseData, deltaData []byte) ([]byte, error) {
	// Parse delta header
	reader := bytes.NewReader(deltaData)

	// Read source size
	sourceSize, err := readVarInt(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read source size: %v", err)
	}
	if sourceSize != int64(len(baseData)) {
		return nil, fmt.Errorf("source size mismatch: expected %d, got %d", len(baseData), sourceSize)
	}

	// Read target size
	targetSize, err := readVarInt(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read target size: %v", err)
	}

	// Apply delta instructions
	result := make([]byte, 0, targetSize)
	for reader.Len() > 0 {
		instruction, err := reader.ReadByte()
		if err != nil {
			return nil, fmt.Errorf("failed to read instruction: %v", err)
		}

		if (instruction & 0x80) != 0 {
			// Copy instruction
			var offset, size int64

			// Read offset
			if (instruction & 0x01) != 0 {
				b, _ := reader.ReadByte()
				offset |= int64(b)
			}
			if (instruction & 0x02) != 0 {
				b, _ := reader.ReadByte()
				offset |= int64(b) << 8
			}
			if (instruction & 0x04) != 0 {
				b, _ := reader.ReadByte()
				offset |= int64(b) << 16
			}
			if (instruction & 0x08) != 0 {
				b, _ := reader.ReadByte()
				offset |= int64(b) << 24
			}

			// Read size
			if (instruction & 0x10) != 0 {
				b, _ := reader.ReadByte()
				size |= int64(b)
			}
			if (instruction & 0x20) != 0 {
				b, _ := reader.ReadByte()
				size |= int64(b) << 8
			}
			if (instruction & 0x40) != 0 {
				b, _ := reader.ReadByte()
				size |= int64(b) << 16
			}

			if size == 0 {
				size = 65536 // Special case: size 0 means 65536
			}

			// Copy from base
			if offset+size > int64(len(baseData)) {
				return nil, fmt.Errorf("copy beyond base data: offset=%d, size=%d, base_len=%d", offset, size, len(baseData))
			}
			result = append(result, baseData[offset:offset+size]...)

		} else {
			// Insert instruction
			insertSize := int(instruction)
			if insertSize == 0 {
				return nil, fmt.Errorf("invalid insert instruction with size 0")
			}

			insertData := make([]byte, insertSize)
			_, err := io.ReadFull(reader, insertData)
			if err != nil {
				return nil, fmt.Errorf("failed to read insert data: %v", err)
			}
			result = append(result, insertData...)
		}
	}

	return result, nil
}

func readVarInt(reader *bytes.Reader) (int64, error) {
	var result int64
	var shift uint

	for {
		b, err := reader.ReadByte()
		if err != nil {
			return 0, err
		}

		result |= int64(b&0x7F) << shift
		if (b & 0x80) == 0 {
			break
		}
		shift += 7
	}

	return result, nil
}

func parseObjectContent(data []byte) (string, []byte, error) {
	// Find null byte separator
	nullIndex := bytes.IndexByte(data, 0)
	if nullIndex == -1 {
		return "", nil, fmt.Errorf("invalid object format: no null separator")
	}

	// Parse header: "type size\0"
	header := string(data[:nullIndex])
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 {
		return "", nil, fmt.Errorf("invalid object header: %s", header)
	}

	objType := parts[0]
	content := data[nullIndex+1:]

	return objType, content, nil
}

func writeTreeFromData(data []byte) (string, error) {
	// Calculate hash
	hash := sha1.Sum(data)
	hashStr := fmt.Sprintf("%x", hash)

	// Create object directory
	objectDir := filepath.Join(".git", "objects", hashStr[:2])
	err := os.MkdirAll(objectDir, 0755)
	if err != nil {
		return "", err
	}

	// Compress and write
	compressedData, err := CompressData(data)
	if err != nil {
		return "", err
	}

	objectPath := filepath.Join(objectDir, hashStr[2:])
	err = os.WriteFile(objectPath, compressedData, 0644)
	if err != nil {
		return "", err
	}

	return hashStr, nil
}

func writeCommitFromData(data []byte) (string, error) {
	// Calculate hash
	hash := sha1.Sum(data)
	hashStr := fmt.Sprintf("%x", hash)

	// Create object directory
	objectDir := filepath.Join(".git", "objects", hashStr[:2])
	err := os.MkdirAll(objectDir, 0755)
	if err != nil {
		return "", err
	}

	// Compress and write
	compressedData, err := CompressData(data)
	if err != nil {
		return "", err
	}

	objectPath := filepath.Join(objectDir, hashStr[2:])
	err = os.WriteFile(objectPath, compressedData, 0644)
	if err != nil {
		return "", err
	}

	return hashStr, nil
}
