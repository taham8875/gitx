package commands

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gitx/object"
)

func CloneCommand(args []string) {
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: gitx clone <url> <dir>\n")
		os.Exit(1)
	}

	repoURL := args[0]
	targetDir := args[1]

	// initialize git repository
	if err := initGitRepo(targetDir); err != nil {
		panic(fmt.Sprintf("Failed to initialize git repo: %v", err))
	}

	// Change to target directory, but go back to original later
	originalDir, _ := os.Getwd()
	defer os.Chdir(originalDir)
	os.Chdir(targetDir)

	// Discover repository info
	headSHA, err := discoverRepository(repoURL)
	if err != nil {
		panic(fmt.Sprintf("Failed to discover repository: %v", err))
	}

	// Fetch packfile
	packfileData, err := fetchPackfile(repoURL, headSHA)
	if err != nil {
		panic(fmt.Sprintf("Failed to fetch packfile: %v", err))
	}

	// Unpack objects
	if err := object.UnpackPackfile(packfileData); err != nil {
		panic(fmt.Sprintf("Failed to unpack objects: %v", err))
	}

	// Checkout files
	if err := object.CheckoutCommit(headSHA); err != nil {
		panic(fmt.Sprintf("Failed to checkout files: %v", err))
	}

	fmt.Printf("Cloned repository to %s\n", targetDir)
}

func initGitRepo(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	for _, subdir := range []string{".git", ".git/objects", ".git/refs"} {
		if err := os.MkdirAll(filepath.Join(dir, subdir), 0755); err != nil {
			return err
		}
	}

	headFileContents := []byte("ref: refs/heads/main\n")
	headPath := filepath.Join(dir, ".git", "HEAD")
	return os.WriteFile(headPath, headFileContents, 0644)
}

func discoverRepository(repoURL string) (string, error) {
	// Convert GitHub URL to info/refs URL
	infoURL := repoURL
	if strings.HasSuffix(repoURL, ".git") {
		infoURL = strings.TrimSuffix(repoURL, ".git")
	}
	infoURL += "/info/refs?service=git-upload-pack"

	// Make HTTP request
	// This is asking: Hey Github, what is branches, commits, etc you support for this repo?
	resp, err := http.Get(infoURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	// Parse pkt-line response
	reader := bufio.NewReader(resp.Body)

	// Read first line (service line)
	line, err := readPktLine(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read service line: %v", err)
	}
	if !strings.HasPrefix(line, "# service=git-upload-pack") {
		return "", fmt.Errorf("invalid service line: %s", line)
	}

	// Read all remaining lines to find HEAD
	for {
		line, err = readPktLine(reader)
		if err != nil {
			if err == io.EOF {
				break
			}
			return "", fmt.Errorf("failed to read line: %v", err)
		}

		// Empty line means end of pkt-line data
		if line == "" {
			continue // Skip flush packets
		}

		// Look for HEAD line: "SHA HEAD\0capabilities"
		// The line contains null bytes, so we need to handle them
		if strings.Contains(line, " HEAD") {
			// Find the position of " HEAD"
			headPos := strings.Index(line, " HEAD")
			if headPos >= 40 {
				// Extract SHA (40 characters before " HEAD")
				sha := line[headPos-40 : headPos]
				if len(sha) == 40 {
					return sha, nil
				}
			}
		}
	}

	return "", fmt.Errorf("no HEAD reference found")
}

func fetchPackfile(repoURL, headSHA string) ([]byte, error) {
	// prepare url
	uploadURL := repoURL
	if strings.HasSuffix(repoURL, ".git") {
		uploadURL = strings.TrimSuffix(repoURL, ".git")
	}
	uploadURL += "/git-upload-pack"

	// prepare request body in pkt-line format:
	// want <sha>\n
	// 0000
	// done\n
	wantLine := fmt.Sprintf("want %s\n", headSHA)
	doneLine := "done\n"

	// convert to pkt-line format
	body := fmt.Sprintf("%04x%s0000%04x%s", len(wantLine)+4, wantLine, len(doneLine)+4, doneLine)

	// make post request
	req, err := http.NewRequest("POST", uploadURL, strings.NewReader(body))
	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	// Check if response is in pkt-line format or raw packfile
	if len(responseBody) > 4 {
		// Check if it starts with "PACK" (raw packfile)
		if string(responseBody[:4]) == "PACK" {
			// It's raw packfile data
			return responseBody, nil
		}

		// Check if it starts with pkt-line length
		lengthStr := string(responseBody[:4])
		if _, err := strconv.ParseInt(lengthStr, 16, 32); err == nil {
			// It's in pkt-line format, parse it
			reader := bufio.NewReader(bytes.NewReader(responseBody))
			var packfileData []byte

			for {
				line, err := readPktLine(reader)
				if err != nil {
					if err == io.EOF {
						// No more pkt-line data, read the rest as raw packfile
						remaining, _ := io.ReadAll(reader)
						packfileData = append(packfileData, remaining...)
						break
					}
					return nil, err
				}

				// Empty line means end of pkt-line data
				if line == "" {
					// Read the rest as raw packfile
					remaining, _ := io.ReadAll(reader)
					packfileData = append(packfileData, remaining...)
					break
				}

				// Check for NAK response
				if strings.HasPrefix(line, "NAK") {
					// NAK means the server is sending all objects
					// The packfile data follows immediately after NAK
					// Read the rest as raw packfile
					remaining, _ := io.ReadAll(reader)
					packfileData = append(packfileData, remaining...)
					break
				}

				// Check sideband type (first byte)
				if len(line) > 0 {
					sidebandType := line[0]
					data := line[1:]

					switch sidebandType {
					case 1: // Packfile data
						packfileData = append(packfileData, []byte(data)...)
					case 2: // Progress messages - ignore
					case 3: // Error messages
						return nil, fmt.Errorf("server error: %s", data)
					}
				}
			}

			return packfileData, nil
		} else {
			// It's raw packfile data
			return responseBody, nil
		}
	}

	return nil, fmt.Errorf("empty response body")
}

func readPktLine(reader *bufio.Reader) (string, error) {
	// Read 4-byte hex length
	lengthBytes := make([]byte, 4)
	_, err := io.ReadFull(reader, lengthBytes)
	if err != nil {
		return "", err
	}

	// Parse hex length
	lengthStr := string(lengthBytes)

	length, err := strconv.ParseInt(lengthStr, 16, 32)
	if err != nil {
		return "", fmt.Errorf("invalid pkt-line length: %s", lengthStr)
	}

	// Length of 4 means flush packet
	if length == 4 {
		return "", nil
	}

	// Length of 0 means flush packet (not EOF)
	if length == 0 {
		return "", nil
	}

	// Read the actual data (length includes the 4 length bytes)
	dataLength := int(length) - 4
	if dataLength < 0 {
		return "", fmt.Errorf("invalid pkt-line length: %d", length)
	}

	data := make([]byte, dataLength)
	_, err = io.ReadFull(reader, data)
	if err != nil {
		return "", err
	}

	// Remove trailing newline if present
	result := string(data)
	if len(result) > 0 && result[len(result)-1] == '\n' {
		result = result[:len(result)-1]
	}

	return result, nil
}
