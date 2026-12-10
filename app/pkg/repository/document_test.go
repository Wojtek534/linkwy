package repository_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// twoUsers returns a container with two users in it, the owner of what a test makes and another.
func twoUsers(t *testing.T) (c *services.Container, owner, other *ent.User) {
	t.Helper()
	c, _ = tests.NewContainer(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err = c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	return c, owner, other
}

// titles returns the documents' titles, in the order given.
func titles(documents []*ent.Document) []string {
	out := make([]string, 0, len(documents))
	for _, record := range documents {
		out = append(out, record.Title)
	}
	return out
}

// It needs the database: a link is saved once for each user, waiting for its page.
func TestDocumentRepository_CreateLink_SavesAnAddressOnce(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, documents := t.Context(), c.Repository.DocumentRepository
	params := domain.LinkCreateParams{Address: "https://go.dev/blog", Trusted: true}

	link, err := documents.CreateLink(ctx, owner.ID, params)
	require.NoError(t, err)
	assert.Equal(t, domain.DocumentStateProcessing, link.DocumentState)
	assert.Equal(t, "go.dev", link.Domain)
	assert.True(t, link.IsTrusted)
	assert.Equal(t, domain.DocumentSourceDefault, link.DocumentSource)

	_, err = documents.CreateLink(ctx, owner.ID, params)
	require.ErrorIs(t, err, domain.ErrLinkExists)
	_, err = documents.CreateLink(ctx, other.ID, params)
	require.NoError(t, err, "another user saves the same address")

	moved, err := documents.MarkDeleted(ctx, owner.ID, []uuid.UUID{link.UUID})
	require.NoError(t, err)
	assert.Equal(t, 1, moved)
	_, err = documents.CreateLink(ctx, owner.ID, params)
	require.NoError(t, err, "an address in the Trash can be saved again")

	_, err = documents.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "not an address"})
	require.Error(t, err)
}

// It needs the database: a user has a site while a live link of theirs stands on it, and another user has
// none of the first's sites.
func TestDocumentRepository_HasSite_ReadsTheUsersLiveLinks(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, documents := t.Context(), c.Repository.DocumentRepository
	link, err := documents.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://go.dev/blog"})
	require.NoError(t, err)

	has, err := documents.HasSite(ctx, owner.ID, "go.dev")
	require.NoError(t, err)
	assert.True(t, has)
	has, err = documents.HasSite(ctx, other.ID, "go.dev")
	require.NoError(t, err)
	assert.False(t, has, "the site is the owner's link, not the other user's")

	_, err = documents.MarkDeleted(ctx, owner.ID, []uuid.UUID{link.UUID})
	require.NoError(t, err)
	has, err = documents.HasSite(ctx, owner.ID, "go.dev")
	require.NoError(t, err)
	assert.False(t, has, "a link in the Trash shows no icon")
}

// It needs the database: a second user reads, changes and deletes nothing of the first's.
func TestDocumentRepository_KeepsAUsersDocumentsToThatUser(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, documents := t.Context(), c.Repository.DocumentRepository
	link, err := documents.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://go.dev/"})
	require.NoError(t, err)
	ids := []uuid.UUID{link.UUID}

	_, err = documents.GetDocumentByUUID(ctx, other.ID, link.UUID, domain.DocumentTypeLink)
	assert.True(t, ent.IsNotFound(err))
	_, err = documents.UpdateLink(ctx, other.ID, link.UUID, domain.LinkUpdateParams{Title: "Taken"})
	assert.True(t, ent.IsNotFound(err))
	assert.True(t, ent.IsNotFound(documents.SetFetched(ctx, other.ID, link.UUID, domain.LinkFacts{Title: "Taken"})))
	assert.True(t, ent.IsNotFound(documents.MarkUsed(ctx, other.ID, link.UUID)))
	marked, err := documents.MarkProcessing(ctx, other.ID, ids)
	require.NoError(t, err)
	assert.Empty(t, marked)
	moved, err := documents.MarkDeleted(ctx, other.ID, ids)
	require.NoError(t, err)
	assert.Zero(t, moved)
	listed, err := documents.GetDocuments(ctx, other.ID, domain.DocumentFilter{})
	require.NoError(t, err)
	assert.Empty(t, listed)
	counts, err := documents.CountDocuments(ctx, other.ID, domain.DocumentFilter{})
	require.NoError(t, err)
	assert.Zero(t, counts.Total())

	kept, err := documents.GetDocumentByUUID(ctx, owner.ID, link.UUID, domain.DocumentTypeLink)
	require.NoError(t, err)
	assert.Empty(t, kept.Title)
	assert.Nil(t, kept.LastUsedAt)
	_, err = documents.GetDocumentByUUID(ctx, owner.ID, link.UUID, domain.DocumentTypeNote)
	assert.True(t, ent.IsNotFound(err), "a link is no note")
}

// It needs the database: what a page said is kept until the user writes the link's words.
func TestDocumentRepository_SetFetched_LeavesTheUsersWordsAlone(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx, documents := t.Context(), c.Repository.DocumentRepository
	link, err := documents.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://go.dev/"})
	require.NoError(t, err)

	require.NoError(t, documents.SetFetched(ctx, owner.ID, link.UUID, domain.LinkFacts{Title: "The Go Programming Language", Description: "Build simple, secure, scalable systems.", Heading: "Go"}))
	fetched, err := documents.GetDocumentByUUID(ctx, owner.ID, link.UUID, domain.DocumentTypeLink)
	require.NoError(t, err)
	assert.Equal(t, domain.DocumentStateActive, fetched.DocumentState)
	assert.Equal(t, "The Go Programming Language", fetched.Title)
	assert.Equal(t, "Go", fetched.Header)

	_, err = documents.UpdateLink(ctx, owner.ID, link.UUID, domain.LinkUpdateParams{Title: "Go", Description: ""})
	require.NoError(t, err)
	marked, err := documents.MarkProcessing(ctx, owner.ID, []uuid.UUID{link.UUID, uuid.New()})
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{link.UUID}, marked)
	require.NoError(t, documents.SetFetched(ctx, owner.ID, link.UUID, domain.LinkFacts{Title: "Another title", Description: "Another description", Heading: "Another heading"}))
	again, err := documents.GetDocumentByUUID(ctx, owner.ID, link.UUID, domain.DocumentTypeLink)
	require.NoError(t, err)
	assert.Equal(t, "Go", again.Title)
	assert.Empty(t, again.Description)
	assert.Equal(t, "Another heading", again.Header)
	assert.Equal(t, domain.DocumentStateActive, again.DocumentState)

	require.NoError(t, documents.SetFetched(ctx, owner.ID, link.UUID, domain.LinkFacts{}), "a page that said nothing still ends the wait")
	require.NoError(t, documents.MarkUsed(ctx, owner.ID, link.UUID))
	used, err := documents.GetDocumentByUUID(ctx, owner.ID, link.UUID, domain.DocumentTypeLink)
	require.NoError(t, err)
	require.NotNil(t, used.LastUsedAt)
	assert.WithinDuration(t, time.Now(), *used.LastUsedAt, time.Minute)
}

// It needs the database: a list holds what its filter names, in its sort's order, a page at a time.
func TestDocumentRepository_GetDocuments_FiltersSortsAndPages(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx, documents := t.Context(), c.Repository.DocumentRepository
	day := func(n int) time.Time { return time.Date(2026, 11, n, 12, 0, 0, 0, time.UTC) }
	link := func(title, site string, created time.Time) *ent.Document {
		record, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeLink).
			SetURL("https://" + site + "/" + title).SetDomain(site).SetTitle(title).SetCreatedAt(created).Save(ctx)
		require.NoError(t, err)
		return record
	}
	beta, alpha := link("Beta", "b.example", day(1)), link("Alpha", "c.example", day(2))
	link("Gamma", "a.example", day(3))
	require.NoError(t, c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeNote).SetTitle("Delta").SetCreatedAt(day(4)).Exec(ctx))
	require.NoError(t, c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeHeader).SetTitle("A header").Exec(ctx))
	require.NoError(t, c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeLink).SetTitle("Deleted").
		SetDocumentState(domain.DocumentStateDeleted).Exec(ctx))
	catalog, err := c.ORM.Catalog.Create().SetUser(owner).SetName("Reading").Save(ctx)
	require.NoError(t, err)
	tag, err := c.ORM.Tag.Create().SetUser(owner).SetName("Later").Save(ctx)
	require.NoError(t, err)
	require.NoError(t, c.ORM.DocumentToCatalog.Create().SetDocument(beta).SetCatalog(catalog).Exec(ctx))
	require.NoError(t, c.ORM.DocumentToTag.Create().SetDocument(alpha).SetTag(tag).Exec(ctx))
	require.NoError(t, documents.MarkUsed(ctx, owner.ID, beta.UUID))

	lists := []struct {
		name   string
		filter domain.DocumentFilter
		want   []string
	}{
		{name: "All items, newest first", filter: domain.DocumentFilter{}, want: []string{"Delta", "Gamma", "Alpha", "Beta"}},
		{name: "oldest first", filter: domain.DocumentFilter{Sort: domain.DocumentSortOldest}, want: []string{"Beta", "Alpha", "Gamma", "Delta"}},
		{name: "by name", filter: domain.DocumentFilter{Sort: domain.DocumentSortNameAsc}, want: []string{"Alpha", "Beta", "Delta", "Gamma"}},
		{name: "by name, backwards", filter: domain.DocumentFilter{Sort: domain.DocumentSortNameDesc}, want: []string{"Gamma", "Delta", "Beta", "Alpha"}},
		{name: "links by site", filter: domain.DocumentFilter{Type: domain.DocumentTypeLink, Sort: domain.DocumentSortSiteAsc}, want: []string{"Gamma", "Beta", "Alpha"}},
		{name: "links by site, backwards", filter: domain.DocumentFilter{Type: domain.DocumentTypeLink, Sort: domain.DocumentSortSiteDesc}, want: []string{"Alpha", "Beta", "Gamma"}},
		{name: "notes", filter: domain.DocumentFilter{Type: domain.DocumentTypeNote}, want: []string{"Delta"}},
		{name: "Unsorted", filter: domain.DocumentFilter{Unsorted: true}, want: []string{"Delta", "Gamma", "Alpha"}},
		{name: "a catalog", filter: domain.DocumentFilter{CatalogID: catalog.ID}, want: []string{"Beta"}},
		{name: "a tag", filter: domain.DocumentFilter{TagID: tag.ID}, want: []string{"Alpha"}},
		{name: "Without tags", filter: domain.DocumentFilter{WithoutTags: true}, want: []string{"Delta", "Gamma", "Beta"}},
		{name: "a page past the last", filter: domain.DocumentFilter{Page: 2}, want: []string{}},
	}
	for _, tt := range lists {
		t.Run(tt.name, func(t *testing.T) {
			listed, err := documents.GetDocuments(ctx, owner.ID, tt.filter)
			require.NoError(t, err)
			assert.Equal(t, tt.want, titles(listed))
		})
	}
	used, err := documents.GetDocuments(ctx, owner.ID, domain.DocumentFilter{Sort: domain.DocumentSortUsed})
	require.NoError(t, err)
	assert.Equal(t, "Beta", used[0].Title, "what was opened last comes first")

	counts, err := documents.CountDocuments(ctx, owner.ID, domain.DocumentFilter{Type: domain.DocumentTypeNote, Page: 3})
	require.NoError(t, err)
	assert.Equal(t, domain.DocumentCounts{Links: 3, Notes: 1}, counts, "the counts are the list's, whatever type and page are asked for")
	counts, err = documents.CountDocuments(ctx, owner.ID, domain.DocumentFilter{Unsorted: true})
	require.NoError(t, err)
	assert.Equal(t, domain.DocumentCounts{Links: 2, Notes: 1}, counts)

	for n := range domain.DocumentPageSize {
		require.NoError(t, c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeLink).
			SetTitle(fmt.Sprintf("More %02d", n)).SetCreatedAt(day(5)).Exec(ctx))
	}
	first, err := documents.GetDocuments(ctx, owner.ID, domain.DocumentFilter{Page: 1})
	require.NoError(t, err)
	second, err := documents.GetDocuments(ctx, owner.ID, domain.DocumentFilter{Page: 2})
	require.NoError(t, err)
	assert.Len(t, first, domain.DocumentPageSize)
	assert.Equal(t, []string{"Delta", "Gamma", "Alpha", "Beta"}, titles(second))
}

// It needs the database: real tags narrow links and notes, and removing or deleting a tag restores Without tags.
func TestDocumentRepository_TagFilters(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, docs, tags := t.Context(), c.Repository.DocumentRepository, c.Repository.TagRepository
	link, err := docs.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://example.com/"})
	require.NoError(t, err)
	note, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeNote).SetTitle("Note").Save(ctx)
	require.NoError(t, err)
	target, err := tags.CreateTag(ctx, owner.ID, domain.TagParams{Name: "Reading", Color: domain.ColorBlue})
	require.NoError(t, err)
	require.NoError(t, tags.SetDocumentTags(ctx, owner.ID, link.UUID, []uuid.UUID{target.UUID}))
	filtered, err := docs.GetDocuments(ctx, owner.ID, domain.DocumentFilter{TagID: target.ID})
	require.NoError(t, err)
	require.Len(t, filtered, 1)
	assert.Equal(t, link.UUID, filtered[0].UUID)
	filtered, err = docs.GetDocuments(ctx, owner.ID, domain.DocumentFilter{WithoutTags: true})
	require.NoError(t, err)
	require.Len(t, filtered, 1)
	assert.Equal(t, note.UUID, filtered[0].UUID)
	counts, err := docs.CountDocuments(ctx, owner.ID, domain.DocumentFilter{TagID: target.ID})
	require.NoError(t, err)
	assert.Equal(t, domain.DocumentCounts{Links: 1}, counts)
	filtered, err = docs.GetDocuments(ctx, other.ID, domain.DocumentFilter{TagID: target.ID})
	require.NoError(t, err)
	assert.Empty(t, filtered)
	require.NoError(t, tags.SetDocumentTags(ctx, owner.ID, link.UUID, nil))
	filtered, err = docs.GetDocuments(ctx, owner.ID, domain.DocumentFilter{WithoutTags: true})
	require.NoError(t, err)
	assert.Len(t, filtered, 2)
	require.NoError(t, tags.SetDocumentTags(ctx, owner.ID, link.UUID, []uuid.UUID{target.UUID}))
	require.NoError(t, tags.DeleteTag(ctx, owner.ID, target.UUID))
	counts, err = docs.CountDocuments(ctx, owner.ID, domain.DocumentFilter{WithoutTags: true})
	require.NoError(t, err)
	assert.Equal(t, 2, counts.Total())
}

// It needs SQLite: competing versions are conditional writes, whitespace survives, and users never cross.
func TestDocumentRepository_Notes(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, docs := t.Context(), c.Repository.DocumentRepository
	original := "    indented code\n\nText with trailing spaces  \n"
	note, err := docs.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Draft", Content: original})
	require.NoError(t, err)
	assert.Equal(t, 1, note.Version)
	assert.Equal(t, original, note.Content)
	saved, err := docs.SaveNote(ctx, owner.ID, note.UUID, 1, "Revised", strings.Repeat("x", 50000))
	require.NoError(t, err)
	assert.Equal(t, 2, saved.Version)
	assert.Len(t, saved.Content, 50000)
	_, err = docs.SaveNote(ctx, owner.ID, note.UUID, 1, "Stale", "lost")
	require.ErrorIs(t, err, domain.ErrNoteStale)
	current, err := docs.GetDocumentByUUID(ctx, owner.ID, note.UUID, domain.DocumentTypeNote)
	require.NoError(t, err)
	assert.Equal(t, "Revised", current.Title)
	_, err = docs.SaveNote(ctx, other.ID, note.UUID, 2, "Taken", "taken")
	assert.True(t, ent.IsNotFound(err))
	_, err = docs.GetDocumentByUUID(ctx, other.ID, note.UUID, domain.DocumentTypeNote)
	assert.True(t, ent.IsNotFound(err))
	_, err = docs.SaveNote(ctx, owner.ID, note.UUID, 2, "Long", strings.Repeat("x", 50001))
	require.Error(t, err)
	_, err = docs.CreateNote(ctx, owner.ID, domain.NoteParams{Content: strings.Repeat("é", 25001)})
	require.Error(t, err, "the schema counts UTF-8 bytes")
	current, err = docs.GetDocumentByUUID(ctx, owner.ID, note.UUID, domain.DocumentTypeNote)
	require.NoError(t, err)
	assert.Equal(t, 2, current.Version)
	link, err := docs.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://example.com/note"})
	require.NoError(t, err)
	_, err = docs.SaveNote(ctx, owner.ID, link.UUID, 1, "Not a note", "text")
	assert.True(t, ent.IsNotFound(err))
	_, err = docs.MarkDeleted(ctx, owner.ID, []uuid.UUID{note.UUID})
	require.NoError(t, err)
	_, err = docs.SaveNote(ctx, owner.ID, note.UUID, 2, "Deleted", "text")
	assert.True(t, ent.IsNotFound(err))
}

// It needs the database: a copy belongs only to a live link, and FTS sees its content without a migration.
func TestDocumentRepository_SetPageCopy(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, repo := t.Context(), c.Repository.DocumentRepository
	link, err := repo.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://example.com/article"})
	require.NoError(t, err)
	note, err := repo.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Private note", Content: "Keep this"})
	require.NoError(t, err)
	require.NoError(t, repo.SetPageCopy(ctx, owner.ID, link.UUID, "First copy"))
	require.True(t, ent.IsNotFound(repo.SetPageCopy(ctx, other.ID, link.UUID, "Other user's text")))
	require.True(t, ent.IsNotFound(repo.SetPageCopy(ctx, owner.ID, note.UUID, "Overwrite a note")))
	require.Error(t, repo.SetPageCopy(ctx, owner.ID, link.UUID, strings.Repeat("ż", domain.LinkCopyMax)))
	require.Error(t, repo.SetPageCopy(ctx, owner.ID, link.UUID, "\xff"))
	require.NoError(t, repo.SetPageCopy(ctx, owner.ID, link.UUID, "An orbital spectrometer reads the sky."))
	found, err := repo.GetDocuments(ctx, owner.ID, domain.DocumentFilter{Text: "orbital spectrometer"})
	require.NoError(t, err)
	require.Len(t, found, 1)
	assert.Equal(t, link.UUID, found[0].UUID)
	assert.Equal(t, "An orbital spectrometer reads the sky.", found[0].Content)
	found, err = repo.GetDocuments(ctx, other.ID, domain.DocumentFilter{Text: "orbital spectrometer"})
	require.NoError(t, err)
	assert.Empty(t, found)
	_, err = repo.MarkDeleted(ctx, owner.ID, []uuid.UUID{link.UUID})
	require.NoError(t, err)
	require.True(t, ent.IsNotFound(repo.SetPageCopy(ctx, owner.ID, link.UUID, "After delete")))
	row, err := c.ORM.Document.Get(ctx, link.ID)
	require.NoError(t, err)
	assert.Equal(t, "An orbital spectrometer reads the sky.", row.Content)
}
