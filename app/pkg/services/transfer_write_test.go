package services

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func TestTransfer_FormatsRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	link := domain.TransferDocument{Type: domain.DocumentTypeLink, URL: "https://example.com/a", Domain: "example.com", Title: "A & B", Description: "Words <here>", Tags: []string{"one", "two"}, CreatedAt: now}
	note := domain.TransferDocument{Type: domain.DocumentTypeNote, Title: "Note: one", Content: "# A\r\n\n**bold**\n\n<unsafe>\n", Tags: []string{"one", "two"}, CreatedAt: now, UpdatedAt: now}
	cases := []struct {
		name, ending string
		write        func(*bytes.Buffer) error
		kind         domain.ImportKind
		title, words string
	}{
		{"links CSV", "csv", func(w *bytes.Buffer) error {
			return WriteLinks(w, "csv", domain.LinksFile{Links: []domain.TransferDocument{link}})
		}, domain.ImportLinks, link.Title, link.Description},
		{"links HTML", "html", func(w *bytes.Buffer) error {
			return WriteLinks(w, "html", domain.LinksFile{Links: []domain.TransferDocument{link}})
		}, domain.ImportLinks, link.Title, link.Description},
		{"links JSON", "json", func(w *bytes.Buffer) error {
			return WriteLinks(w, "json", domain.LinksFile{Links: []domain.TransferDocument{link}})
		}, domain.ImportLinks, link.Title, link.Description},
		{"notes CSV", "csv", func(w *bytes.Buffer) error {
			return WriteNotes(w, "csv", domain.NotesFile{Notes: []domain.TransferDocument{note}})
		}, domain.ImportNotes, note.Title, note.Content},
		{"notes JSON", "json", func(w *bytes.Buffer) error {
			return WriteNotes(w, "json", domain.NotesFile{Notes: []domain.TransferDocument{note}})
		}, domain.ImportNotes, note.Title, note.Content},
		{"notes ZIP", "zip", func(w *bytes.Buffer) error {
			return WriteNotes(w, "zip", domain.NotesFile{Notes: []domain.TransferDocument{note, note}})
		}, domain.ImportNotes, note.Title, note.Content},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			require.NoError(t, tt.write(&output))
			file, err := ReadImport(tt.ending, bytes.NewReader(output.Bytes()), int64(output.Len()))
			require.NoError(t, err)
			assert.Equal(t, tt.kind, file.Kind)
			require.NotEmpty(t, file.Documents)
			assert.Equal(t, tt.title, file.Documents[0].Title)
			assert.Equal(t, []string{"one", "two"}, file.Documents[0].Tags)
			if file.Kind == domain.ImportNotes {
				assert.Equal(t, tt.words, file.Documents[0].Content)
			} else {
				assert.Equal(t, tt.words, file.Documents[0].Description)
			}
		})
	}
	var output bytes.Buffer
	require.NoError(t, WriteNotes(&output, "html", domain.NotesFile{Notes: []domain.TransferDocument{note}}))
	assert.Contains(t, output.String(), "<strong>bold</strong>")
	assert.NotContains(t, output.String(), "<unsafe>")
	output.Reset()
	require.NoError(t, WriteLinks(&output, "csv", domain.LinksFile{Links: []domain.TransferDocument{{Title: "=1+1", Description: "@evil", URL: "https://example.com/"}}}))
	assert.Contains(t, output.String(), "'=1+1")
	assert.Contains(t, output.String(), "'@evil")
}
