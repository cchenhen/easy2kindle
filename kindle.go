package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// DetectKindlePath returns the path to the Kindle volume if found
func DetectKindlePath() (string, bool) {
	// Mac specific detection
	// Look for volumes that contain "Kindle" in the name
	matches, _ := filepath.Glob("/Volumes/*")
	for _, m := range matches {
		if strings.Contains(strings.ToLower(filepath.Base(m)), "kindle") {
			return m, true
		}
	}
	return "", false
}

// TransferResult holds the result of a transfer operation
type TransferResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func CopyToKindle(bookPath string, kindlePath string) error {
	// Destination: kindlePath/documents/
	// Most Kindles use 'documents' folder. Some might be at root or elsewhere, but 'documents' is standard.
	destDir := filepath.Join(kindlePath, "documents")

	// Check if documents dir exists, if not maybe it's just root or 'books' (rare)
	// We try to create it if it doesn't exist, which is safe on FAT32 usually.
	if _, err := os.Stat(destDir); os.IsNotExist(err) {
		// Fallback or create. Let's try to create.
		if err := os.MkdirAll(destDir, 0755); err != nil {
			// If we can't create 'documents', maybe just drop in root?
			// But Kindle usually scans documents.
			return fmt.Errorf("could not access documents folder on Kindle: %v", err)
		}
	}

	fileName := filepath.Base(bookPath)
	destPath := filepath.Join(destDir, fileName)

	src, err := os.Open(bookPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

// ConvertMetadata is a placeholder.
// Real conversion requires tools like 'ebook-convert' (Calibre)
func ConvertAndCopy(bookPath string, kindlePath string) error {
	// For now, we only support Direct Copy.
	// In future: call exec.Command("ebook-convert", bookPath, newPath)
	return CopyToKindle(bookPath, kindlePath)
}
