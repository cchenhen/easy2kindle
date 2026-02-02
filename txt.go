package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

type TxtChapter struct {
	Title   string
	Content string
}

// ParseTxtChapters reads a text file and extracts chapter titles
// customPattern: optional regex string. If empty, uses default broad pattern.
func ParseTxtChapters(path string, customPattern string) ([]string, error) {
	f, reader, err := openTextFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(reader)
	// Increase buffer size for long lines
	const maxCapacity = 1024 * 1024
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)

	var chapters []string
	re, err := getChapterRegex(customPattern)
	if err != nil {
		fmt.Printf("Regex error: %v\n", err)
	}
	if re == nil {
		// Fallback safe regex
		re = regexp.MustCompile(`^\s*Chapter\s+\d+`)
	}

	for scanner.Scan() {
		line := scanner.Text()
		if len(line) > 100 {
			continue
		}
		if re.MatchString(line) {
			chapters = append(chapters, strings.TrimSpace(line))
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return chapters, nil
}

// SplitTxtByChapters reads the file and splits it into chapters based on the pattern
func SplitTxtByChapters(path string, customPattern string) ([]TxtChapter, error) {
	f, reader, err := openTextFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(reader)
	const maxCapacity = 5 * 1024 * 1024 // 5MB line buffer just in case
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)

	re, _ := getChapterRegex(customPattern)
	if re == nil {
		// If no regex matches, treat whole file as one chapter
		content, err := io.ReadAll(reader)
		if err != nil {
			return nil, err
		}
		return []TxtChapter{{Title: "全文", Content: string(content)}}, nil
	}

	var chapters []TxtChapter
	var currentTitle = "前言" // Default for content before first chapter
	var currentContent strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		// Check if line is a chapter title
		isTitle := false
		if len(line) < 100 && re.MatchString(line) {
			isTitle = true
		}

		if isTitle {
			// Save previous chapter if it has content
			if currentContent.Len() > 0 {
				chapters = append(chapters, TxtChapter{
					Title:   currentTitle,
					Content: currentContent.String(),
				})
			}
			// Start new chapter
			currentTitle = strings.TrimSpace(line)
			currentContent.Reset()
		} else {
			currentContent.WriteString(line + "\n")
		}
	}

	// Add last chapter
	if currentContent.Len() > 0 {
		chapters = append(chapters, TxtChapter{
			Title:   currentTitle,
			Content: currentContent.String(),
		})
	}

	return chapters, nil
}

func getChapterRegex(customPattern string) (*regexp.Regexp, error) {
	var re *regexp.Regexp
	var err error

	if customPattern != "" {
		re, err = regexp.Compile(customPattern)
		if err == nil {
			return re, nil
		}
	}

	// Broad default pattern for Chinese and English chapters
	// Support Unicode whitespace (e.g. full-width space \u3000)
	defaultPattern := `^[\s\p{Zs}]*(第[\s\p{Zs}]*[0-9零一二三四五六七八九十百千两]+[\s\p{Zs}]*[章回节卷部]|(?i:chapter|section|part)[\s\p{Zs}]+\d+)`
	return regexp.Compile(defaultPattern)
}

// openTextFile detects encoding, handles BOM, and returns a UTF-8 reader
// It tries UTF-8 (with optional BOM) first, then falls back to GB18030
func openTextFile(path string) (*os.File, io.Reader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}

	// Read head to detect encoding
	buf := make([]byte, 4096)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		f.Close()
		return nil, nil, err
	}
	sample := buf[:n]

	// Reset file pointer
	if _, err := f.Seek(0, 0); err != nil {
		f.Close()
		return nil, nil, err
	}

	// 1. Check UTF-8 BOM
	if len(sample) >= 3 && sample[0] == 0xEF && sample[1] == 0xBB && sample[2] == 0xBF {
		// Skip BOM
		if _, err := f.Seek(3, 0); err != nil {
			f.Close()
			return nil, nil, err
		}
		return f, f, nil
	}

	// 2. Check Valid UTF-8
	if isPrettyMuchUTF8(sample) {
		return f, f, nil
	}

	// 3. Fallback to GB18030 (superset of GBK)
	decoder := simplifiedchinese.GB18030.NewDecoder()
	return f, transform.NewReader(f, decoder), nil
}

func isPrettyMuchUTF8(b []byte) bool {
	if len(b) == 0 {
		return true
	}
	for len(b) > 0 {
		r, size := utf8.DecodeRune(b)
		if r == utf8.RuneError {
			// Allow truncation at the end
			if len(b) < 4 {
				return true
			}
			return false
		}
		b = b[size:]
	}
	return true
}

// ConvertToUTF8 is a helper (legacy stub)
func ConvertToUTF8(r io.Reader) io.Reader {
	return r
}
