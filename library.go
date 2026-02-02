package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Book struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Author         string   `json:"author"`
	Description    string   `json:"description"` // Added description
	Format         string   `json:"format"`      // epub, mobi, pdf, etc.
	FilePath       string   `json:"filePath"`
	AddedAt        int64    `json:"addedAt"`
	CoverPath      string   `json:"coverPath"` // Optional: Path to extracted cover
	Chapters       []string `json:"chapters"`
	ChapterPattern string   `json:"chapterPattern"` // List of chapter titles
}

type Library struct {
	Books    []Book `json:"books"`
	mutex    sync.Mutex
	DataPath string
	CoverDir string // Directory to store covers
}

func NewLibrary(basePath string) *Library {
	if basePath == "" {
		return &Library{
			Books: []Book{},
		}
	}
	coverDir := filepath.Join(basePath, "covers")
	// ignore error for simplicity
	_ = os.MkdirAll(basePath, 0755)
	_ = os.MkdirAll(coverDir, 0755)

	l := &Library{
		DataPath: filepath.Join(basePath, "library.json"),
		CoverDir: coverDir,
		Books:    []Book{}, // init empty slice
	}
	l.Load()
	return l
}

func (l *Library) Load() {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	data, err := os.ReadFile(l.DataPath)
	if err == nil {
		json.Unmarshal(data, &l.Books)
	}
}

func (l *Library) Save() {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	data, err := json.MarshalIndent(l.Books, "", "  ")
	if err != nil {
		fmt.Println("Error marshalling library:", err)
		return
	}
	err = os.WriteFile(l.DataPath, data, 0644)
	if err != nil {
		fmt.Println("Error saving library:", err)
	}
}

func (l *Library) AddBook(path string) Book {
	// Simple metadata extraction (mocking it mostly for now as specialized libs are needed for creating real metadata from epub/mobi)
	// In real world, we'd use a parser. For now, use filename.
	filename := filepath.Base(path)
	ext := filepath.Ext(filename)
	name := filename
	if len(ext) > 0 {
		name = filename[0 : len(filename)-len(ext)]
	}

	id := fmt.Sprintf("%d", time.Now().UnixNano())

	// Attempt to extract cover if epub
	var coverPath string
	if ext == ".epub" {
		extractedPath, err := ExtractEpubCover(path, l.CoverDir, id)
		if err == nil {
			coverPath = extractedPath
		}
	}

	var chapters []string
	if ext == ".txt" {
		// Parse chapters for TXT
		parsed, err := ParseTxtChapters(path, "")
		if err == nil {
			chapters = parsed
		}
	} else if ext == ".epub" {
		parsed, err := ParseEpubChapters(path)
		if err == nil {
			chapters = parsed
		}
	}

	b := Book{
		ID:        id,
		Title:     name,
		Author:    "Unknown",
		Format:    "unknown",
		FilePath:  path,
		AddedAt:   time.Now().Unix(),
		CoverPath: coverPath,
		Chapters:  chapters,
	}

	if len(ext) > 1 {
		b.Format = ext[1:] // remove dot
	}

	l.mutex.Lock()
	l.Books = append(l.Books, b)
	l.mutex.Unlock()
	l.Save()
	return b
}

func (l *Library) UpdateBook(updatedBook Book) {
	l.mutex.Lock()
	for i, b := range l.Books {
		if b.ID == updatedBook.ID {
			// Update fields
			l.Books[i].Title = updatedBook.Title
			l.Books[i].Author = updatedBook.Author
			l.Books[i].Description = updatedBook.Description
			l.Books[i].CoverPath = updatedBook.CoverPath
			l.Books[i].Chapters = updatedBook.Chapters
			l.Books[i].ChapterPattern = updatedBook.ChapterPattern
			break
		}
	}
	l.mutex.Unlock()
	l.Save()
}

func (l *Library) DeleteBook(id string) []Book {
	l.mutex.Lock()
	fmt.Printf("Library: Deleting book with ID: %s. Current count: %d\n", id, len(l.Books))
	newBooks := []Book{}
	found := false
	for _, b := range l.Books {
		if b.ID != id {
			newBooks = append(newBooks, b)
		} else {
			found = true
		}
	}
	l.Books = newBooks
	l.mutex.Unlock()

	if found {
		fmt.Printf("Library: Book found and deleted. New count: %d\n", len(l.Books))
		l.Save()
	} else {
		fmt.Printf("Library: Book with ID %s NOT found.\n", id)
	}

	return l.Books
}

func (l *Library) GetBook(id string) (Book, error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	for _, b := range l.Books {
		if b.ID == id {
			return b, nil
		}
	}
	return Book{}, fmt.Errorf("book not found")
}
