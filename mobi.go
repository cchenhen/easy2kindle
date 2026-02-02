package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
	"time"

	"github.com/leotaku/mobi"
	"golang.org/x/text/language"
)

// ConvertTxtToMobi converts a TXT file to MOBI (KF8/AZW3 format primarily)
func ConvertTxtToMobi(txtPath, outputPath, title, author, coverPath, chapterPattern string) error {
	// 1. Parse TXT
	chapters, err := SplitTxtByChapters(txtPath, chapterPattern)
	if err != nil {
		return fmt.Errorf("failed to parse txt: %w", err)
	}

	// 2. Prepare Mobi Book
	// Initialize with basic metadata
	mbook := mobi.Book{
		Title:       title,
		Authors:     []string{author},
		CreatedDate: time.Now(),
		UniqueID:    uint32(time.Now().Unix()),
		Language:    language.Chinese, // Defaulting to Chinese
	}

	// 3. Add Content
	var mobiChapters []mobi.Chapter
	for _, chap := range chapters {
		var contentBuilder strings.Builder
		contentBuilder.WriteString(fmt.Sprintf("<h1>%s</h1>", chap.Title))
		lines := strings.Split(chap.Content, "\n")
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" {
				escaped := htmlEscape(trimmed)
				contentBuilder.WriteString(fmt.Sprintf("<p>%s</p>\n", escaped))
			}
		}

		mobiChapters = append(mobiChapters, mobi.Chapter{
			Title:  chap.Title,
			Chunks: mobi.Chunks(contentBuilder.String()),
		})
	}
	mbook.Chapters = mobiChapters

	// 4. Set Cover
	if coverPath != "" {
		f, err := os.Open(coverPath)
		if err == nil {
			defer f.Close()
			img, _, err := image.Decode(f)
			if err == nil {
				mbook.CoverImage = img
			}
		}
	}

	// 5. Write to file
	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer f.Close()

	// Convert to PalmDB and write
	db := mbook.Realize()
	if err := db.Write(f); err != nil {
		return fmt.Errorf("failed to write mobi: %w", err)
	}

	return nil
}
