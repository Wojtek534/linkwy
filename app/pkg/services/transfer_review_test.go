package services

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

func TestTransfer_CSVReversibleEscaping(t *testing.T) {
	for _, text := range []string{"- first\r\n- second\n", "'- first", "''literal", "=1+1", "+title", "@name", "\tindent", "\rcarriage", "ordinary", ""} {
		t.Run(text, func(t *testing.T) {
			for _, kind := range []string{"notes", "links"} {
				var output bytes.Buffer
				if kind == "notes" {
					require.NoError(t, WriteNotes(&output, "csv", domain.NotesFile{Notes: []domain.TransferDocument{{Title: text, Content: text}}}))
				} else {
					require.NoError(t, WriteLinks(&output, "csv", domain.LinksFile{Links: []domain.TransferDocument{{URL: "https://example.com/", Title: text, Description: text}}}))
				}
				rows, err := csv.NewReader(bytes.NewReader(output.Bytes())).ReadAll()
				require.NoError(t, err)
				for _, cell := range rows[1] {
					if cell != "" {
						assert.NotContains(t, "=+-@\t\r", string(cell[0]), "spreadsheet formula prefix")
					}
				}
				read, err := ReadImport("csv", bytes.NewReader(output.Bytes()), int64(output.Len()))
				require.NoError(t, err)
				require.Len(t, read.Documents, 1)
				assert.Equal(t, text, read.Documents[0].Title)
				if kind == "notes" {
					assert.Equal(t, text, read.Documents[0].Content)
				} else {
					assert.Equal(t, text, read.Documents[0].Description)
				}
			}
		})
	}
	for _, external := range []string{"Title,Content\nExternal,'- first\n", "Title,Content\nExternal,- first\n"} {
		read, err := ReadImport("csv", strings.NewReader(external), int64(len(external)))
		require.NoError(t, err)
		assert.Equal(t, strings.TrimSuffix(strings.Split(external, ",")[2], "\n"), read.Documents[0].Content)
	}
}

func TestTransfer_CatalogSharedNoteIdentity(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner, domain.NoteParams{Title: "Same words", Content: "- first\n"})
	require.NoError(t, err)
	twin, err := c.Repository.DocumentRepository.CreateNote(ctx, owner, domain.NoteParams{Title: note.Title, Content: note.Content})
	require.NoError(t, err)
	for i, name := range []string{"One", "Two"} {
		catalog, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: name, Color: domain.ColorBlue})
		require.NoError(t, err)
		require.NoError(t, c.Repository.CatalogRepository.AddDocuments(ctx, owner, catalog.UUID, []uuid.UUID{note.UUID}))
		if i == 0 {
			require.NoError(t, c.Repository.CatalogRepository.AddDocuments(ctx, owner, catalog.UUID, []uuid.UUID{twin.UUID}))
		}
	}
	file, err := repository.NewTransferRepository(c.ORM).ExportCatalogs(ctx, owner)
	require.NoError(t, err)
	var output bytes.Buffer
	require.NoError(t, WriteCatalogs(&output, file))
	read, err := ReadImport("json", bytes.NewReader(output.Bytes()), int64(output.Len()))
	require.NoError(t, err)
	other := newAccount(t, c, "import@example.com")
	preview, err := c.Transfer.Preview(ctx, other.ID, read)
	require.NoError(t, err)
	assert.Equal(t, 2, preview.New)
	assert.Equal(t, 2, preview.Notes)
	result, err := c.Transfer.Import(ctx, other.ID, read)
	require.NoError(t, err)
	assert.Equal(t, preview, result.ImportPlan)
	notes, err := c.ORM.Document.Query().Where(document.UserID(other.ID)).All(ctx)
	require.NoError(t, err)
	require.Len(t, notes, 2)
	counts := []int{}
	for _, doc := range notes {
		catalogs, err := c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, other.ID, doc.UUID)
		require.NoError(t, err)
		counts = append(counts, len(catalogs))
		assert.Equal(t, note.Content, doc.Content)
		assert.NotEqual(t, note.UUID, doc.UUID, "file-local identities do not refer to an existing account's note")
	}
	assert.ElementsMatch(t, []int{1, 2}, counts)
}

func TestTransfer_CatalogNoteIDsAreOptionalAndUnambiguous(t *testing.T) {
	for _, tt := range []struct {
		name, first, second string
		wantErr             bool
		notes               int
	}{
		{name: "older file without identities", first: `{"type":"note","title":"Same","content":"Same"}`, second: `{"type":"note","title":"Same","content":"Same"}`, notes: 2},
		{name: "shared identity", first: `{"note_id":"shared","type":"note","title":"Same","content":"Same"}`, second: `{"note_id":"shared","type":"note","title":"Same","content":"Same"}`, notes: 1},
		{name: "different notes claiming one identity", first: `{"note_id":"shared","type":"note","title":"Same","content":"Same"}`, second: `{"note_id":"shared","type":"note","title":"Same","content":"Different"}`, wantErr: true},
		{name: "identity on a link", first: `{"note_id":"shared","type":"link","url":"https://example.com/","title":"Link"}`, second: `{"type":"note","title":"Note"}`, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := `{"catalogs":[{"name":"One","documents":[` + tt.first + `]},{"name":"Two","documents":[` + tt.second + `]}]}`
			read, err := ReadImport("json", strings.NewReader(source), int64(len(source)))
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			c := newArchiveContainer(t, domain.EditionDesktop)
			result, err := c.Transfer.Import(t.Context(), c.LocalUser.ID, read)
			require.NoError(t, err)
			assert.Equal(t, tt.notes, result.Notes)
			assert.Equal(t, tt.notes, c.ORM.Document.Query().CountX(t.Context()))
		})
	}
}

func TestTransfer_RefusesNoteIDsOutsideCatalogDocuments(t *testing.T) {
	for _, source := range []string{
		`{"notes":[{"note_id":"shared","title":"Same","content":"Same"},{"note_id":"shared","title":"Same","content":"Same"}]}`,
		`{"name":"Work","documents":[{"type":"note","note_id":"shared","title":"Same","content":"Same"},{"type":"note","note_id":"shared","title":"Same","content":"Same"}]}`,
	} {
		t.Run(source, func(t *testing.T) {
			_, err := ReadImport("json", strings.NewReader(source), int64(len(source)))
			require.ErrorContains(t, err, "catalog")
		})
	}
}

func BenchmarkPrepareImport_Links(b *testing.B) {
	file := domain.ImportFile{Kind: domain.ImportLinks, Documents: make([]domain.TransferDocument, domain.ImportMaxItems)}
	for i := range file.Documents {
		file.Documents[i] = domain.TransferDocument{Type: domain.DocumentTypeLink, URL: "https://example.com/", CatalogPath: []string{"One", "Two", "Three", "Four", "Five"}}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if err := prepareImport(&file); err != nil {
			b.Fatal(err)
		}
	}
}

func TestTransfer_JSONDocumentShapes(t *testing.T) {
	for _, source := range []string{
		`{"links":[{"url":"https://example.com","content":"wrong"}]}`,
		`{"links":[{"type":"note","url":"https://example.com"}]}`,
		`{"notes":[{"url":"https://example.com","content":"text"}]}`,
		`{"notes":[{"type":"link","content":"text"}]}`,
		`{"catalogs":[{"name":"Root","documents":[{"type":"header","title":"wrong"}]}]}`,
		`{"catalogs":[{"name":"Root","subcatalogs":[{"name":"Child","documents":[{"type":"link","url":"https://example.com","content":"wrong"}]}]}]}`,
		`{"documents":[{"type":"header","title":"Heading","content":"wrong"}]}`,
		`{"documents":[{"type":"unknown","title":"wrong"}]}`,
		`{"documents":[{"type":"note","content":"text","domain":"example.com"}]}`,
	} {
		t.Run(source, func(t *testing.T) {
			_, err := ReadImport("json", strings.NewReader(source), int64(len(source)))
			require.Error(t, err)
		})
	}
	// Omitted types in the one-kind files and the metadata from prior writers remain accepted.
	for _, source := range []string{
		`{"exported_at":"2026-12-05T12:00:00Z","total":1,"links":[{"url":"https://example.com","domain":"example.com","title":"Link","description":"Words","created_at":"2026-12-05T12:00:00Z","updated_at":"2026-12-05T12:00:00Z"}]}`,
		`{"total":1,"notes":[{"title":"Note","content":"Words","description":"Metadata"}]}`,
		`{"version":"1","total":1,"catalogs":[{"name":"Root","level":0,"documents":[{"type":"note","note_id":"shared","content":"text"}]}]}`,
		`{"documents":[{"type":"header","title":"Heading","description":"Words","order":1},{"type":"note","content":"text","order":2}]}`,
	} {
		_, err := ReadImport("json", strings.NewReader(source), int64(len(source)))
		require.NoError(t, err, source)
	}
}

func TestTransfer_EmptyFolderSegmentsPreviewAndCommit(t *testing.T) {
	for _, path := range []string{"Work/", "/Work", "Work//Reading", " / Work / / Reading / ", "///", "Work/Reading"} {
		t.Run(path, func(t *testing.T) {
			source := "Title,Content,Folder\nNote,Words," + path + "\n"
			file, err := ReadImport("csv", strings.NewReader(source), int64(len(source)))
			require.NoError(t, err)
			if path == "///" {
				assert.Empty(t, file.Documents[0].CatalogPath)
			} else if strings.Contains(path, "Reading") {
				assert.Equal(t, []string{"Work", "Reading"}, file.Documents[0].CatalogPath)
			} else {
				assert.Equal(t, []string{"Work"}, file.Documents[0].CatalogPath)
			}
			c := newArchiveContainer(t, domain.EditionDesktop)
			preview, err := c.Transfer.Preview(t.Context(), c.LocalUser.ID, file)
			require.NoError(t, err)
			assert.Zero(t, preview.Refused)
			result, err := c.Transfer.Import(t.Context(), c.LocalUser.ID, file)
			require.NoError(t, err)
			assert.Equal(t, preview, result.ImportPlan)
			for _, catalog := range c.ORM.Catalog.Query().AllX(t.Context()) {
				assert.NotEmpty(t, catalog.Name)
			}
		})
	}
}

func TestTransfer_TagNamesRoundTrip(t *testing.T) {
	tags := []string{"Paris, France", "one", "two", `quotes " & < >`, "=formula"}
	for _, format := range []string{"csv", "html", "json"} {
		t.Run(format, func(t *testing.T) {
			var output bytes.Buffer
			require.NoError(t, WriteLinks(&output, format, domain.LinksFile{Links: []domain.TransferDocument{{Type: domain.DocumentTypeLink, URL: "https://example.com", Tags: tags}}}))
			read, err := ReadImport(format, bytes.NewReader(output.Bytes()), int64(output.Len()))
			require.NoError(t, err)
			assert.Equal(t, tags, read.Documents[0].Tags)
		})
	}
	for _, format := range []string{"csv", "json", "zip"} {
		var output bytes.Buffer
		require.NoError(t, WriteNotes(&output, format, domain.NotesFile{Notes: []domain.TransferDocument{{Type: domain.DocumentTypeNote, Title: "Note", Content: "Words", Tags: tags}}}))
		read, err := ReadImport(format, bytes.NewReader(output.Bytes()), int64(output.Len()))
		require.NoError(t, err)
		assert.Equal(t, tags, read.Documents[0].Tags)
	}
	for _, source := range []struct{ ending, text string }{
		{"csv", "URL,Tags\nhttps://example.com,\"one, two\"\n"},
		{"html", `<!DOCTYPE NETSCAPE-Bookmark-file-1><DL><DT><A HREF="https://example.com" TAGS="one, two">Link</A></DL>`},
	} {
		read, err := ReadImport(source.ending, strings.NewReader(source.text), int64(len(source.text)))
		require.NoError(t, err)
		assert.Equal(t, []string{"one", "two"}, read.Documents[0].Tags)
	}
}

func TestTransfer_EmptyMarkdownIsWithheld(t *testing.T) {
	var output bytes.Buffer
	require.ErrorIs(t, WriteNotes(&output, "zip", domain.NotesFile{}), ErrNoMarkdownNotes)
	assert.Zero(t, output.Len())
}

func TestTransfer_WorkpodDoesNotReloadPriorLines(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionDesktop)
	// The repository may check ownership and membership, but must not load all previous lines.
	importing := true
	c.ORM.DocumentToWorkpod.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, query ent.Query) (ent.Value, error) {
			value, err := next.Query(ctx, query)
			if importing {
				if lines, ok := value.([]*ent.DocumentToWorkpod); ok && len(lines) > 1 {
					return nil, fmt.Errorf("reloaded %d prior workpod lines", len(lines))
				}
			}
			return value, err
		})
	}))
	rows := []domain.TransferDocument{{Type: domain.DocumentTypeHeader, Title: "Start"}}
	for i := range 100 {
		rows = append(rows, domain.TransferDocument{Type: domain.DocumentTypeNote, Title: fmt.Sprintf("Note %d", i), Content: "Words", Order: len(rows)})
	}
	rows = append(rows, domain.TransferDocument{Type: domain.DocumentTypeLink, URL: "https://example.com", Title: "First", Order: 101}, domain.TransferDocument{Type: domain.DocumentTypeHeader, Title: "Middle", Order: 102}, domain.TransferDocument{Type: domain.DocumentTypeLink, URL: "https://example.com", Title: "Repeated", Tags: []string{"Later"}, Order: 103})
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(t.Context(), c.LocalUser.ID, domain.WorkpodParams{Name: "Work", Color: domain.ColorBlue})
	require.NoError(t, err)
	saved, err := c.ORM.Document.Create().SetUserID(c.LocalUser.ID).SetDocumentType(domain.DocumentTypeLink).SetURL("https://example.com").SetTitle("First").Save(t.Context())
	require.NoError(t, err)
	library, err := readImportLibrary(t.Context(), c.ORM, c.LocalUser.ID, importRecords{})
	require.NoError(t, err)
	library.addresses["https://example.com"] = saved.UUID
	run := importRun{orm: c.ORM, userID: c.LocalUser.ID, library: library, pod: pod.UUID, placed: map[int]bool{}}
	for _, row := range rows {
		require.NoError(t, run.document(t.Context(), importDocument{item: row, workpod: true}))
	}

	importing = false
	pods, err := c.Repository.WorkpodRepository.ListWorkpods(t.Context(), c.LocalUser.ID)
	require.NoError(t, err)
	require.Len(t, pods, 1)
	exported, err := repository.NewTransferRepository(c.ORM).ExportWorkpod(t.Context(), c.LocalUser.ID, pods[0].UUID)
	require.NoError(t, err)
	require.Len(t, exported.Documents, 103)
	assert.Equal(t, "Start", exported.Documents[0].Title)
	for i := range 100 {
		assert.Equal(t, fmt.Sprintf("Note %d", i), exported.Documents[i+1].Title)
	}
	assert.Equal(t, "First", exported.Documents[101].Title)
	assert.Equal(t, []string{"Later"}, exported.Documents[101].Tags)
	assert.Equal(t, "Middle", exported.Documents[102].Title)
}

func TestTransfer_JSONRejectsNullRowsAndNoncanonicalFields(t *testing.T) {
	for _, source := range []string{
		`{"links":[{"url":"https://example.com","content":"wrong"}],"links":[{"url":"https://example.com"}]}`,
		`{"catalogs":[{"name":"Root","documents":[],"documents":[null]}]}`,
		`{"notes":[null]}`,
		`{"links":[null]}`,
		`{"documents":[null]}`,
		`{"catalogs":[null]}`,
		`{"catalogs":[{"name":"Root","documents":[null]}]}`,
		`{"catalogs":[{"name":"Root","subcatalogs":[{"name":"Child","documents":[null]}]}]}`,
		`{"catalogs":[{"name":"Root","Documents":[{"type":"note","content":"text","url":"https://example.com"}]}]}`,
		`{"catalogs":[{"name":"Root","Subcatalogs":[{"name":"Child","documents":[{"type":"header","title":"Wrong"}]}]}]}`,
		`{"notes":[],"Notes":[{"title":"Bypass","content":"text","url":"https://example.com"}]}`,
		`{"notes":[{"Title":"Noncanonical","content":"text"}]}`,
		`{"catalogs":[{"name":"Root","documentſ":[{"type":"header","title":"Wrong"}]}]}`,
	} {
		t.Run(source, func(t *testing.T) {
			_, err := ReadImport("json", strings.NewReader(source), int64(len(source)))
			require.Error(t, err)
		})
	}
	for _, source := range []string{`{"notes":[]}`, `{"notes":null}`, `{"links":[]}`, `{"catalogs":[]}`, `{"catalogs":[{"name":"Root","documents":null,"subcatalogs":[]}]}`, `{"documents":[]}`} {
		_, err := ReadImport("json", strings.NewReader(source), int64(len(source)))
		require.NoError(t, err, source)
	}
}

func TestTransfer_EmptyTagArraysAndLegacyNull(t *testing.T) {
	for _, tags := range [][]string{nil, {}} {
		for _, notes := range []bool{false, true} {
			var output bytes.Buffer
			if notes {
				require.NoError(t, WriteNotes(&output, "csv", domain.NotesFile{Notes: []domain.TransferDocument{{Title: "Note", Content: "Words", Tags: tags}}}))
			} else {
				require.NoError(t, WriteLinks(&output, "csv", domain.LinksFile{Links: []domain.TransferDocument{{URL: "https://example.com", Title: "Link", Tags: tags}}}))
			}
			rows, err := csv.NewReader(bytes.NewReader(output.Bytes())).ReadAll()
			require.NoError(t, err)
			for i, name := range rows[0] {
				if name == "Tags" {
					assert.Equal(t, "[]", rows[1][i])
				}
			}
			for _, encoded := range []string{output.String(), strings.ReplaceAll(output.String(), "[]", "null")} {
				read, err := ReadImport("csv", strings.NewReader(encoded), int64(len(encoded)))
				require.NoError(t, err)
				require.Len(t, read.Documents, 1)
				assert.Empty(t, read.Documents[0].Tags)
			}
		}
	}
}

func TestTransfer_LegacyCrossKindFieldsExportAndReimport(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	link, err := c.ORM.Document.Create().SetUserID(owner).SetDocumentType(domain.DocumentTypeLink).SetTitle("Legacy link").SetURL("https://example.com/").SetDomain("example.com").SetContent("Content from the earlier importer").Save(ctx)
	require.NoError(t, err)
	note, err := c.ORM.Document.Create().SetUserID(owner).SetDocumentType(domain.DocumentTypeNote).SetTitle("Legacy note").SetContent("# Markdown").SetURL("https://example.com/note").SetDomain("example.com").Save(ctx)
	require.NoError(t, err)
	catalog, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: "Root", Color: domain.ColorBlue})
	require.NoError(t, err)
	ids := []uuid.UUID{link.UUID, note.UUID}
	require.NoError(t, c.Repository.CatalogRepository.AddDocuments(ctx, owner, catalog.UUID, ids))
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner, domain.WorkpodParams{Name: "Work", Color: domain.ColorBlue})
	require.NoError(t, err)
	require.NoError(t, c.Repository.WorkpodRepository.AddDocuments(ctx, owner, pod.UUID, ids))
	header, err := c.Repository.WorkpodRepository.AddHeader(ctx, owner, pod.UUID, domain.HeaderParams{Title: "Heading"})
	require.NoError(t, err)
	_, err = header.Update().SetURL("https://example.com/header").SetContent("Stray header content").Save(ctx)
	require.NoError(t, err)
	exports := repository.NewTransferRepository(c.ORM)
	for _, kind := range []string{"links", "notes", "catalogs", "workpod"} {
		t.Run(kind, func(t *testing.T) {
			var output bytes.Buffer
			switch kind {
			case "links":
				file, err := exports.ExportLinks(ctx, owner)
				require.NoError(t, err)
				require.NoError(t, WriteLinks(&output, "json", file))
			case "notes":
				file, err := exports.ExportNotes(ctx, owner)
				require.NoError(t, err)
				require.NoError(t, WriteNotes(&output, "json", file))
			case "catalogs":
				file, err := exports.ExportCatalogs(ctx, owner)
				require.NoError(t, err)
				require.NoError(t, WriteCatalogs(&output, file))
			case "workpod":
				file, err := exports.ExportWorkpod(ctx, owner, pod.UUID)
				require.NoError(t, err)
				require.NoError(t, WriteWorkpod(&output, file))
			}
			read, err := ReadImport("json", bytes.NewReader(output.Bytes()), int64(output.Len()))
			require.NoError(t, err, output.String())
			for _, record := range flattenImport(read).documents {
				switch record.item.Type {
				case domain.DocumentTypeLink:
					assert.Empty(t, record.item.Content)
				case domain.DocumentTypeNote:
					assert.Empty(t, record.item.URL)
					assert.Empty(t, record.item.Domain)
					assert.Equal(t, note.Content, record.item.Content)
				case domain.DocumentTypeHeader:
					assert.Empty(t, record.item.URL)
					assert.Empty(t, record.item.Content)
				}
			}
			other, err := c.ORM.User.Create().SetEmail(kind + "@example.com").Save(ctx)
			require.NoError(t, err)
			preview, err := c.Transfer.Preview(ctx, other.ID, read)
			require.NoError(t, err)
			result, err := c.Transfer.Import(ctx, other.ID, read)
			require.NoError(t, err)
			assert.Equal(t, preview, result.ImportPlan)
		})
	}
	assert.Equal(t, link.Content, c.ORM.Document.GetX(ctx, link.ID).Content, "export must not rewrite stored data")
}
