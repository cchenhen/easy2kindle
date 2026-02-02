package main

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/bmaupin/go-epub"
)

// ContainerXML represents struct for META-INF/container.xml
type ContainerXML struct {
	Rootfiles []struct {
		FullPath  string `xml:"full-path,attr"`
		MediaType string `xml:"media-type,attr"`
	} `xml:"rootfiles>rootfile"`
}

// PackageXML represents minimal struct for OPF file (package.opf)
type PackageXML struct {
	Metadata struct {
		Meta []struct {
			Name    string `xml:"name,attr"`
			Content string `xml:"content,attr"`
		} `xml:"meta"`
	} `xml:"metadata"`
	Manifest struct {
		Items []struct {
			ID         string `xml:"id,attr"`
			Href       string `xml:"href,attr"`
			MediaType  string `xml:"media-type,attr"`
			Properties string `xml:"properties,attr"`
		} `xml:"item"`
	} `xml:"manifest"`
	Spine struct {
		Toc string `xml:"toc,attr"` // for Epub 2 NCX
	} `xml:"spine"`
}

// NCX represents toc.ncx structure for Epub 2
type NCX struct {
	NavMap struct {
		NavPoints []NavPoint `xml:"navPoint"`
	} `xml:"navMap"`
}

type NavPoint struct {
	PlayOrder int        `xml:"playOrder,attr"`
	NavLabel  NavLabel   `xml:"navLabel"`
	Content   NavContent `xml:"content"`
	NavPoints []NavPoint `xml:"navPoint"` // Nested
}

type NavLabel struct {
	Text string `xml:"text"`
}

type NavContent struct {
	Src string `xml:"src,attr"`
}

// ConvertTxtToEpub converts a TXT file to EPUB
func ConvertTxtToEpub(txtPath, outputPath, title, author, coverPath, chapterPattern string) error {
	// 1. Parse TXT
	chapters, err := SplitTxtByChapters(txtPath, chapterPattern)
	if err != nil {
		return fmt.Errorf("failed to parse txt: %w", err)
	}

	// 2. Create EPUB
	e := epub.NewEpub(title)
	e.SetAuthor(author)

	// 3. Set Cover
	if coverPath != "" {
		// Verify cover exists
		if _, err := os.Stat(coverPath); err == nil {
			e.SetCover(coverPath, "")
		}
	}

	// 4. Add Sections
	for _, chap := range chapters {
		// Format content: wrap lines in <p>
		var htmlBuilder strings.Builder
		htmlBuilder.WriteString(fmt.Sprintf("<h1>%s</h1>", chap.Title))

		lines := strings.Split(chap.Content, "\n")
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" {
				// Basic HTML escaping could be good here if needed, but go-epub might handle some?
				// go-epub AddSection takes body string. We should be safe with basic text.
				// But '&', '<', '>' in text might break XML.
				escaped := htmlEscape(trimmed)
				htmlBuilder.WriteString(fmt.Sprintf("<p>%s</p>\n", escaped))
			}
		}

		_, err := e.AddSection(chap.Title, htmlBuilder.String(), "", "")
		if err != nil {
			return fmt.Errorf("failed to add chapter %s: %w", chap.Title, err)
		}
	}

	// 5. Write to file
	err = e.Write(outputPath)
	if err != nil {
		return fmt.Errorf("failed to save epub: %w", err)
	}

	return nil
}

func htmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

func ExtractEpubCover(epubPath, outputDir, bookID string) (string, error) {
	r, err := zip.OpenReader(epubPath)
	if err != nil {
		return "", err
	}
	defer r.Close()

	// 1. Find full path of OPF from META-INF/container.xml
	var opfPath string
	for _, f := range r.File {
		if f.Name == "META-INF/container.xml" {
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			var container ContainerXML
			if err := xml.NewDecoder(rc).Decode(&container); err == nil {
				if len(container.Rootfiles) > 0 {
					opfPath = container.Rootfiles[0].FullPath
				}
			}
			rc.Close()
			break
		}
	}

	if opfPath == "" {
		return "", fmt.Errorf("could not find opf path")
	}

	// 2. Read OPF to find cover image href
	var coverHref string
	var opfDir = filepath.Dir(opfPath)
	if opfDir == "." {
		opfDir = ""
	}

	for _, f := range r.File {
		if f.Name == opfPath {
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			var pkg PackageXML
			if err := xml.NewDecoder(rc).Decode(&pkg); err == nil {
				// Strategy A: look for properties="cover-image" (EPUB 3)
				for _, item := range pkg.Manifest.Items {
					if strings.Contains(item.Properties, "cover-image") {
						coverHref = item.Href
						break
					}
				}

				// Strategy B: look for <meta name="cover" content="item-id" /> (EPUB 2)
				if coverHref == "" {
					var coverID string
					for _, meta := range pkg.Metadata.Meta {
						if meta.Name == "cover" {
							coverID = meta.Content
							break
						}
					}
					if coverID != "" {
						for _, item := range pkg.Manifest.Items {
							if item.ID == coverID {
								coverHref = item.Href
								break
							}
						}
					}
				}
			}
			rc.Close()
			break
		}
	}

	if coverHref == "" {
		return "", fmt.Errorf("cover found")
	}

	// Adjust cover path relative to zip root
	// coverHref is relative to OPF file
	fullCoverPath := coverHref
	if opfDir != "" {
		fullCoverPath = filepath.Join(opfDir, coverHref)
		// zip uses forward slashes
		fullCoverPath = strings.ReplaceAll(fullCoverPath, "\\", "/")
	}

	// 3. Extract the file
	for _, f := range r.File {
		if f.Name == fullCoverPath {
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			defer rc.Close()

			ext := filepath.Ext(fullCoverPath)
			if ext == "" {
				ext = ".jpg"
			} // default
			outName := bookID + ext
			outPath := filepath.Join(outputDir, outName)

			outFile, err := os.Create(outPath)
			if err != nil {
				return "", err
			}
			defer outFile.Close()

			_, err = io.Copy(outFile, rc)
			if err != nil {
				return "", err
			}

			return outPath, nil
		}
	}

	return "", fmt.Errorf("cover file not found in zip")
}

// ParseEpubChapters extracts chapters from NCX (EPUB 2)
func ParseEpubChapters(epubPath string) ([]string, error) {
	r, err := zip.OpenReader(epubPath)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	// 1. Find OPF
	var opfPath string
	for _, f := range r.File {
		if f.Name == "META-INF/container.xml" {
			rc, err := f.Open()
			if err == nil {
				var container ContainerXML
				if err := xml.NewDecoder(rc).Decode(&container); err == nil {
					if len(container.Rootfiles) > 0 {
						opfPath = container.Rootfiles[0].FullPath
					}
				}
				rc.Close()
			}
			break
		}
	}
	if opfPath == "" {
		return nil, fmt.Errorf("no opf")
	}

	// 2. Find TOC href from OPF
	var tocHref string
	var opfDir = filepath.Dir(opfPath)
	if opfDir == "." {
		opfDir = ""
	}

	for _, f := range r.File {
		if f.Name == opfPath {
			rc, err := f.Open()
			if err == nil {
				var pkg PackageXML
				if err := xml.NewDecoder(rc).Decode(&pkg); err == nil {
					// Use Spine toc attr (Epub 2)
					tocID := pkg.Spine.Toc
					if tocID != "" {
						for _, item := range pkg.Manifest.Items {
							if item.ID == tocID {
								tocHref = item.Href
								break
							}
						}
					}
				}
				rc.Close()
			}
			break
		}
	}

	if tocHref == "" {
		// Try finding toc.ncx explicitly if standard fails (common in simple epubs)
		tocHref = "toc.ncx"
		if opfDir != "" {
			// Actually let's just search for any .ncx file
			for _, f := range r.File {
				if strings.HasSuffix(f.Name, ".ncx") {
					tocHref = f.Name
					break
				}
			}
		}
	} else {
		if opfDir != "" {
			tocHref = filepath.Join(opfDir, tocHref)
			tocHref = strings.ReplaceAll(tocHref, "\\", "/")
		}
	}

	// 3. Parse NCX
	var chapters []string
	foundNCX := false
	for _, f := range r.File {
		if f.Name == tocHref || strings.HasSuffix(f.Name, ".ncx") { // Fallback to any ncx
			rc, err := f.Open()
			if err == nil {
				var ncx NCX
				if err := xml.NewDecoder(rc).Decode(&ncx); err == nil {
					foundNCX = true
					for _, point := range ncx.NavMap.NavPoints {
						chapters = append(chapters, strings.TrimSpace(point.NavLabel.Text))
						// Nested chapters? For now just top level
						for _, sub := range point.NavPoints {
							chapters = append(chapters, "  "+strings.TrimSpace(sub.NavLabel.Text))
						}
					}
				}
				rc.Close()
			}
			break
		}
	}

	if !foundNCX {
		return nil, fmt.Errorf("ncx not found")
	}

	return chapters, nil
}
