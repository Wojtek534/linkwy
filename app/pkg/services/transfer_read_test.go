package services

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func readTransferFixture(t *testing.T, ending, text string) domain.ImportFile {
	t.Helper()
	file, err := ReadImport(ending, strings.NewReader(text), int64(len(text)))
	require.NoError(t, err)
	return file
}

func TestReadImport_StrictFormatsAndLimits(t *testing.T) {
	cases := []struct{ name, ending, text, message string }{
		{"unknown root", "json", `{"links":[],"surprise":true}`, "unknown field"},
		{"unknown row", "json", `{"links":[{"url":"https://example.com","surprise":true}]}`, "unknown field"},
		{"trailing value", "json", `{"links":[]} {}`, "after its value"},
		{"old HTML notes", "json", `{"notes":[{"title":"Old","content":"<p>Text</p>","content_plain":"Text"}]}`, "archive"},
		{"two kinds", "json", `{"links":[],"notes":[]}`, "exactly one"},
		{"not supported", "pdf", "%PDF-1.0", "Choose"},
		{"too many rows", "csv", "URL\n" + strings.Repeat("https://example.com\n", 10001), "10,000"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ReadImport(tt.ending, strings.NewReader(tt.text), int64(len(tt.text)))
			require.Error(t, err)
			assert.Contains(t, strings.ToLower(err.Error()), strings.ToLower(tt.message))
		})
	}
	file := readTransferFixture(t, "csv", "Tags,Excerpt,Link,Name,Folder\nnews,Words,https://EXAMPLE.com/#part,Title,Work/Reading\n")
	require.Len(t, file.Documents, 1)
	assert.Equal(t, "https://example.com/", file.Documents[0].URL)
	assert.Equal(t, []string{"Work", "Reading"}, file.Documents[0].CatalogPath)
	invalid := readTransferFixture(t, "json", `{"links":[{"url":"javascript:alert(1)","title":"Bad"}]}`)
	assert.NotEmpty(t, invalid.Documents[0].Refusal)
	long := domain.NotesFile{Notes: []domain.TransferDocument{{Title: "Whole note", Content: strings.Repeat("a", 50001)}}}
	data, err := json.Marshal(long)
	require.NoError(t, err)
	note := readTransferFixture(t, "json", string(data))
	assert.Len(t, note.Documents[0].Content, 50001)
	assert.Contains(t, note.Documents[0].Refusal, "50,000")
	clipped := readTransferFixture(t, "csv", "URL,Title\nhttps://example.com,"+strings.Repeat("é", 200)+"\n")
	assert.Len(t, clipped.Documents[0].Title, 250)
	assert.Equal(t, 1, clipped.Documents[0].Truncated)
}

func TestReadImport_BrowserFoldersAndDepth(t *testing.T) {
	for _, root := range []string{"Bookmarks Bar", "Bookmarks Toolbar"} {
		for _, depth := range []int{3, 7} {
			t.Run(fmt.Sprintf("%s-%d", root, depth), func(t *testing.T) {
				text := `<!DOCTYPE NETSCAPE-Bookmark-file-1><TITLE>Bookmarks</TITLE><H1>Bookmarks</H1><DL><p><DT><H3>` + root + `</H3><DL><p>`
				for i := range depth {
					text += fmt.Sprintf("<DT><H3>Folder %d</H3><DL><p>", i)
				}
				text += `<DT><A HREF="https://example.com/page" TAGS="one, two">A &amp; B</A><DD>Description` + strings.Repeat("</DL><p>", depth+2)
				file := readTransferFixture(t, "html", text)
				require.Len(t, file.Documents, 1)
				row := file.Documents[0]
				assert.Len(t, row.CatalogPath, min(depth, 5))
				assert.Equal(t, "Folder 0", row.CatalogPath[0])
				assert.Equal(t, fmt.Sprintf("Folder %d", depth-1), row.CatalogPath[len(row.CatalogPath)-1])
				assert.Len(t, file.CatalogPaths, depth)
				assert.Equal(t, "A & B", row.Title)
				assert.Equal(t, "Description", row.Description)
			})
		}
	}
}

func TestReadImport_NotesZipRefusesHostileEntries(t *testing.T) {
	for _, name := range []string{"../outside.md", "script.js", "nested/folder/note.md"} {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			writer := zip.NewWriter(&output)
			entry, err := writer.Create(name)
			require.NoError(t, err)
			_, err = entry.Write([]byte("# text"))
			require.NoError(t, err)
			require.NoError(t, writer.Close())
			_, err = ReadImport("zip", bytes.NewReader(output.Bytes()), int64(output.Len()))
			require.Error(t, err)
		})
	}
}
