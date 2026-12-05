package services

import (
	"archive/zip"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// WriteLinks writes one of the three portable live-link formats.
func WriteLinks(w io.Writer, format string, file domain.LinksFile) error {
	switch format {
	case "json":
		if err := json.NewEncoder(w).Encode(file); err != nil {
			return fmt.Errorf("writing links JSON: %w", err)
		}
	case "csv":
		rows := [][]string{{"URL", "Title", "Description", "Site", "Tags", "Created at", transferTagsEncodingColumn}}
		for _, item := range file.Links {
			rows = append(rows, []string{item.URL, item.Title, item.Description, item.Domain, transferTagsJSON(item.Tags), item.CreatedAt.Format(time.RFC3339), transferTagsEncoding})
		}
		return writeTransferCSV(w, rows)
	case "html":
		return executeTransferHTML(w, `<!DOCTYPE NETSCAPE-Bookmark-file-1>
<META HTTP-EQUIV="Content-Type" CONTENT="text/html; charset=UTF-8">
<TITLE>Bookmarks</TITLE><H1>Bookmarks</H1>
<DL><p><DT><H3>Linkwy</H3><DL><p>
{{range .Links}}<DT><A HREF="{{.URL}}" ADD_DATE="{{.CreatedAt.Unix}}" TAGS="{{join .Tags}}" DATA-LINKWY-TAGS="{{tagsJSON .Tags}}">{{.Title}}</A>
<DD>{{.Description}}
{{end}}</DL><p></DL><p>`, file)
	default:
		return fmt.Errorf("unknown links format %q", format)
	}
	return nil
}

// WriteNotes writes Markdown notes as JSON, CSV, a reading page, or a ZIP with YAML front matter.
func WriteNotes(w io.Writer, format string, file domain.NotesFile) error {
	switch format {
	case "json":
		if err := json.NewEncoder(w).Encode(file); err != nil {
			return fmt.Errorf("writing notes JSON: %w", err)
		}
	case "csv":
		rows := [][]string{{"Title", "Content", "Tags", "Created at", transferTagsEncodingColumn}}
		for _, item := range file.Notes {
			rows = append(rows, []string{item.Title, item.Content, transferTagsJSON(item.Tags), item.CreatedAt.Format(time.RFC3339), transferTagsEncoding})
		}
		return writeTransferCSV(w, rows)
	case "html":
		return executeTransferHTML(w, `<!doctype html><html lang="en"><meta charset="utf-8"><title>Linkwy notes</title><body>{{range .Notes}}<article><h1>{{.Title}}</h1>{{markdown .Content}}</article>{{end}}</body></html>`, file)
	case "zip":
		return writeNotesZip(w, file)
	default:
		return fmt.Errorf("unknown notes format %q", format)
	}
	return nil
}

// This column distinguishes reversible Linkwy quoting from ordinary external CSV data.
const transferCSVEncodingColumn = "Linkwy CSV encoding"
const transferCSVEncoding = "apostrophe-v1"

func writeTransferCSV(w io.Writer, rows [][]string) error {
	writer := csv.NewWriter(w)
	for i, row := range rows {
		if i > 0 {
			for j, text := range row {
				row[j] = domain.CSVCell(text)
			}
		}
		if i == 0 {
			row = append(row, transferCSVEncodingColumn)
		} else {
			row = append(row, transferCSVEncoding)
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("writing CSV: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("flushing CSV: %w", err)
	}
	return nil
}

func executeTransferHTML(w io.Writer, source string, file any) error {
	page, err := template.New("export").Funcs(template.FuncMap{"join": func(tags []string) string { return strings.Join(tags, ", ") }, "tagsJSON": transferTagsJSON, "markdown": func(source string) (template.HTML, error) {
		rendered, err := RenderMarkdown(source)
		if err != nil {
			return "", err
		}
		return rendered.HTML, nil
	}}).Parse(source)
	if err != nil {
		return fmt.Errorf("building export HTML: %w", err)
	}
	if err = page.Execute(w, file); err != nil {
		return fmt.Errorf("writing export HTML: %w", err)
	}
	return nil
}

// ErrNoMarkdownNotes explains why an empty Markdown download is withheld.
var ErrNoMarkdownNotes = errors.New("there are no live notes to export as Markdown")

func writeNotesZip(w io.Writer, file domain.NotesFile) (err error) {
	if len(file.Notes) == 0 {
		return ErrNoMarkdownNotes
	}
	archive := zip.NewWriter(w)
	defer func() {
		if closeErr := archive.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("closing notes ZIP: %w", closeErr)
		}
	}()
	taken := map[string]bool{}
	for _, item := range file.Notes {
		entry, err := archive.CreateHeader(&zip.FileHeader{Name: domain.NoteFileName(item.Title, taken), Method: zip.Store})
		if err != nil {
			return fmt.Errorf("creating note entry: %w", err)
		}
		meta := struct {
			Title     string    `yaml:"title"`
			Tags      []string  `yaml:"tags"`
			CreatedAt time.Time `yaml:"created_at"`
			UpdatedAt time.Time `yaml:"updated_at"`
		}{item.Title, item.Tags, item.CreatedAt, item.UpdatedAt}
		front, err := yaml.Marshal(meta)
		if err != nil {
			return fmt.Errorf("writing note front matter: %w", err)
		}
		if _, err = io.WriteString(entry, "---\n"+string(front)+"---\n"+item.Content); err != nil {
			return fmt.Errorf("writing note: %w", err)
		}
	}
	return nil
}

// WriteCatalogs writes the portable catalog tree.
func WriteCatalogs(w io.Writer, file domain.CatalogsFile) error {
	if err := json.NewEncoder(w).Encode(file); err != nil {
		return fmt.Errorf("writing catalogs JSON: %w", err)
	}
	return nil
}

// WriteWorkpod writes one workpod's lines in their saved order.
func WriteWorkpod(w io.Writer, file domain.WorkpodFile) error {
	if err := json.NewEncoder(w).Encode(file); err != nil {
		return fmt.Errorf("writing workpod JSON: %w", err)
	}
	return nil
}

// A separate marker preserves the legacy comma-list interpretation for external CSVs.
const transferTagsEncodingColumn = "Linkwy tags encoding"
const transferTagsEncoding = "json-v1"

func transferTagsJSON(tags []string) string {
	if len(tags) == 0 {
		return "[]"
	}
	// A slice of strings is always JSON encodable.
	data, _ := json.Marshal(tags)
	return string(data)
}
