package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	stdruntime "runtime"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx     context.Context
	library *Library
	config  Config
}

// NewApp creates a new App application struct
func NewApp() *App {
	config := LoadConfig()
	return &App{
		library: NewLibrary(config.LibraryPath),
		config:  config,
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// ImportBook opens a file dialog and adds the selected book to library
func (a *App) ImportBook() Book {
	selection, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Import Book",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "E-Books (*.epub, *.mobi, *.azw3, *.pdf, *.txt)",
				Pattern:     "*.epub;*.mobi;*.azw3;*.pdf;*.txt;*.kfx",
			},
		},
	})

	if err != nil || selection == "" {
		return Book{}
	}

	return a.library.AddBook(selection)
}

func (a *App) GetBooks() []Book {
	// Return in-memory state. Load() is called on startup.
	a.library.mutex.Lock()
	defer a.library.mutex.Unlock()
	return a.library.Books
}

func (a *App) DeleteBook(id string) []Book {
	fmt.Printf("App: DeleteBook called for ID: %s\n", id)
	newList := a.library.DeleteBook(id)
	fmt.Printf("App: DeleteBook finished. New count: %d\n", len(newList))
	return newList
}

func (a *App) DetectKindle() string {
	path, found := DetectKindlePath()
	if found {
		return path
	}
	return ""
}

func (a *App) SyncToKindle(bookID string, kindlePath string) TransferResult {
	// Find book
	var targetBook Book
	found := false
	for _, b := range a.library.Books {
		if b.ID == bookID {
			targetBook = b
			found = true
			break
		}
	}

	if !found {
		return TransferResult{Success: false, Message: "图书未找到 (Book not found)"}
	}

	err := CopyToKindle(targetBook.FilePath, kindlePath)
	if err != nil {
		return TransferResult{Success: false, Message: fmt.Sprintf("传输失败: %v", err)}
	}

	return TransferResult{Success: true, Message: "传输成功"}
}

func (a *App) UpdateBook(b Book) []Book {
	a.library.UpdateBook(b)
	return a.library.Books
}

func (a *App) ImportCover(bookID string) string {
	selection, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Cover Image",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Images (*.jpg, *.png, *.jpeg)",
				Pattern:     "*.jpg;*.png;*.jpeg",
			},
		},
	})

	if err != nil || selection == "" {
		return ""
	}

	// Copy to cover dir
	ext := filepath.Ext(selection)
	dest := filepath.Join(a.library.CoverDir, bookID+ext)

	input, err := os.ReadFile(selection)
	if err != nil {
		return ""
	}
	err = os.WriteFile(dest, input, 0644)
	if err != nil {
		return ""
	}

	return dest
}

// ReScanChapters parses the book again with a custom regex
func (a *App) ReScanChapters(bookID string, customPattern string) []string {
	a.library.mutex.Lock()

	var bookIndex = -1
	for i := range a.library.Books {
		if a.library.Books[i].ID == bookID {
			bookIndex = i
			break
		}
	}

	if bookIndex == -1 {
		a.library.mutex.Unlock()
		return []string{}
	}

	bk := &a.library.Books[bookIndex]
	if bk.Format != "txt" && bk.Format != "epub" {
		current := bk.Chapters
		a.library.mutex.Unlock()
		return current
	}

	filePath := bk.FilePath
	fileFormat := bk.Format
	a.library.mutex.Unlock()

	var chapters []string
	var err error

	if fileFormat == "txt" {
		chapters, err = ParseTxtChapters(filePath, customPattern)
	} else if fileFormat == "epub" {
		chapters, err = ParseEpubChapters(filePath)
	}

	a.library.mutex.Lock()
	// Re-find book in case it moved/deleted (unlikely but safe)
	bookIndex = -1
	for i := range a.library.Books {
		if a.library.Books[i].ID == bookID {
			bookIndex = i
			break
		}
	}
	if bookIndex != -1 && err == nil {
		a.library.Books[bookIndex].Chapters = chapters
		if fileFormat == "txt" {
			a.library.Books[bookIndex].ChapterPattern = customPattern
		}
	}
	a.library.mutex.Unlock()

	if err == nil {
		a.library.Save()
		return chapters
	}

	return []string{}
}

func (a *App) GetBookCover(bookID string) string {
	var path string
	a.library.mutex.Lock()
	for _, b := range a.library.Books {
		if b.ID == bookID {
			path = b.CoverPath
			break
		}
	}
	a.library.mutex.Unlock()

	if path == "" {
		return ""
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	// Determine mime type simple
	mimeType := "image/jpeg"
	if filepath.Ext(path) == ".png" {
		mimeType = "image/png"
	}

	// base64
	return fmt.Sprintf("data:%s;base64,%s", mimeType, base64.StdEncoding.EncodeToString(data))
}

func (a *App) ReadImageBase64(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	mimeType := "image/jpeg"
	if filepath.Ext(path) == ".png" {
		mimeType = "image/png"
	}
	return fmt.Sprintf("data:%s;base64,%s", mimeType, base64.StdEncoding.EncodeToString(data))
}

// ConvertToEpub converts a book to epub format
func (a *App) ConvertToEpub(bookID string, customPattern string) (string, error) {
	fmt.Printf("App: ConvertToEpub called for bookID: %s\n", bookID)
	book, err := a.library.GetBook(bookID)
	if err != nil {
		fmt.Printf("App: ConvertToEpub - Book not found: %v\n", err)
		return "", err
	}

	if book.Format != "txt" {
		return "", fmt.Errorf("conversion only supported for TXT files currently")
	}

	baseName := strings.TrimSuffix(book.FilePath, filepath.Ext(book.FilePath))
	outputPath := baseName + ".epub"

	patternToUse := customPattern
	if patternToUse == "" {
		patternToUse = book.ChapterPattern
	}

	fmt.Printf("App: Starting conversion to %s\n", outputPath)
	fmt.Printf("App: With Title='%s', Author='%s', CoverPath='%s', Pattern='%s'\n", book.Title, book.Author, book.CoverPath, patternToUse)
	err = ConvertTxtToEpub(book.FilePath, outputPath, book.Title, book.Author, book.CoverPath, patternToUse)
	if err != nil {
		fmt.Printf("App: Conversion failed: %v\n", err)
		return "", err
	}
	fmt.Printf("App: Conversion success\n")

	newBook := a.library.AddBook(outputPath)

	// Copy cover from source if available
	if book.CoverPath != "" {
		input, err := os.ReadFile(book.CoverPath)
		if err == nil {
			ext := filepath.Ext(book.CoverPath)
			dest := filepath.Join(a.library.CoverDir, newBook.ID+ext)
			err = os.WriteFile(dest, input, 0644)
			if err == nil {
				newBook.CoverPath = dest
				a.library.UpdateBook(newBook)
			}
		}
	}

	return outputPath, nil
}

// ConvertToMobi converts a book to mobi format
func (a *App) ConvertToMobi(bookID string, customPattern string) (string, error) {
	fmt.Printf("App: ConvertToMobi called for bookID: %s\n", bookID)
	book, err := a.library.GetBook(bookID)
	if err != nil {
		fmt.Printf("App: ConvertToMobi - Book not found: %v\n", err)
		return "", err
	}

	if book.Format != "txt" {
		return "", fmt.Errorf("conversion only supported for TXT files currently")
	}

	baseName := strings.TrimSuffix(book.FilePath, filepath.Ext(book.FilePath))
	outputPath := baseName + ".mobi"

	patternToUse := customPattern
	if patternToUse == "" {
		patternToUse = book.ChapterPattern
	}

	fmt.Printf("App: Starting conversion to %s\n", outputPath)
	fmt.Printf("App: With Title='%s', Author='%s', CoverPath='%s', Pattern='%s'\n", book.Title, book.Author, book.CoverPath, patternToUse)
	err = ConvertTxtToMobi(book.FilePath, outputPath, book.Title, book.Author, book.CoverPath, patternToUse)
	if err != nil {
		fmt.Printf("App: Conversion failed: %v\n", err)
		return "", err
	}
	fmt.Printf("App: Conversion success\n")

	newBook := a.library.AddBook(outputPath)

	// Copy cover from source if available
	if book.CoverPath != "" {
		input, err := os.ReadFile(book.CoverPath)
		if err == nil {
			ext := filepath.Ext(book.CoverPath)
			dest := filepath.Join(a.library.CoverDir, newBook.ID+ext)
			err = os.WriteFile(dest, input, 0644)
			if err == nil {
				newBook.CoverPath = dest
				a.library.UpdateBook(newBook)
			}
		}
	}

	return outputPath, nil
}

func (a *App) GetLibrarySettings() Config {
	return a.config
}

func (a *App) SelectLibraryPath() string {
	selection, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择书库位置 (Select Library Location)",
	})
	if err != nil {
		return ""
	}
	return selection
}

func (a *App) SetLibraryPath(path string, moveData bool) string {
	if path == "" {
		return "Invalid path"
	}
	if path == a.config.LibraryPath {
		return ""
	}

	// Determine old paths
	if moveData && a.config.LibraryPath != "" {
		oldLib := filepath.Join(a.config.LibraryPath, "library.json")
		newLib := filepath.Join(path, "library.json")

		// Create new dir if needed
		os.MkdirAll(path, 0755)

		// Copy library.json
		input, err := os.ReadFile(oldLib)
		if err == nil {
			os.WriteFile(newLib, input, 0644)
		}

		// Copy covers
		oldCovers := filepath.Join(a.config.LibraryPath, "covers")
		newCovers := filepath.Join(path, "covers")
		os.MkdirAll(newCovers, 0755)

		entries, _ := os.ReadDir(oldCovers)
		for _, entry := range entries {
			if !entry.IsDir() {
				data, err := os.ReadFile(filepath.Join(oldCovers, entry.Name()))
				if err == nil {
					os.WriteFile(filepath.Join(newCovers, entry.Name()), data, 0644)
				}
			}
		}
	}

	a.config.LibraryPath = path
	SaveConfig(a.config)
	a.library = NewLibrary(path)
	return ""
}

func (a *App) ShowInFileManager(path string) {
	fmt.Printf("Opening in file manager: %s (OS: %s)\n", path, stdruntime.GOOS)
	var cmd *exec.Cmd
	switch stdruntime.GOOS {
	case "darwin":
		cmd = exec.Command("open", "-R", path)
	case "windows":
		cmd = exec.Command("explorer", "/select,", path)
	default:
		// linux fallback (xdg-open opens folder, might not select file)
		cmd = exec.Command("xdg-open", filepath.Dir(path))
	}
	if cmd != nil {
		err := cmd.Run()
		if err != nil {
			fmt.Printf("Error opening file manager: %v\n", err)
		}
	}
}
