package repository_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// The index must find word interiors, rank a name above body text, treat operators literally, and never leak
// another user's objects. Triggers must remove deleted objects and follow subsequent edits.
func TestSearch_LiteralRankedAndOwned(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx := t.Context()
	name, err := c.ORM.Document.Create().SetUser(owner).SetDocumentType(domain.DocumentTypeLink).SetTitle("Photolithography reference").Save(ctx)
	require.NoError(t, err)
	body, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Notebook", Content: "Photolithography, NEAR and x*y and a \"quotation\". 100%_ literal."})
	require.NoError(t, err)
	cat, err := c.ORM.Catalog.Create().SetUser(owner).SetName("Photolithography catalog").Save(ctx)
	require.NoError(t, err)
	pod, err := c.ORM.Workpod.Create().SetUser(owner).SetName("Photolithography workpod").Save(ctx)
	require.NoError(t, err)
	search := c.Repository.SearchRepository
	results, err := search.Search(ctx, owner.ID, "lith", nil, 8)
	require.NoError(t, err)
	require.Len(t, results, 4)
	docs, err := search.Search(ctx, owner.ID, "lith", []domain.SearchKind{domain.SearchKindDocument}, 8)
	require.NoError(t, err)
	require.Len(t, docs, 2)
	assert.Equal(t, name.UUID, docs[0].UUID)
	assert.Equal(t, domain.SearchKindDocument, docs[0].Kind)
	assert.Equal(t, domain.DocumentTypeLink, docs[0].DocumentType)
	assert.Equal(t, body.UUID, docs[1].UUID, "name matches outrank source text")
	for _, text := range []string{"NEAR", "x*y", `"quotation"`, "100%_"} {
		results, err = search.Search(ctx, owner.ID, text, nil, 8)
		require.NoError(t, err, text)
		require.Len(t, results, 1, text)
		assert.Equal(t, body.UUID, results[0].UUID)
	}
	for _, text := range []string{`"`, "*", "NEAR(", "title:Notebook", "foo OR bar", `'; DROP TABLE documents;--`, "nonexistent"} {
		_, err = search.Search(ctx, owner.ID, text, nil, 8)
		require.NoError(t, err, text)
	}
	for _, text := range []string{"li", "lith", "NEAR"} {
		results, err = search.Search(ctx, other.ID, text, nil, 8)
		require.NoError(t, err)
		assert.Empty(t, results)
	}
	results, err = search.Search(ctx, owner.ID, "li", []domain.SearchKind{domain.SearchKindCatalog}, 8)
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, cat.UUID, results[0].UUID)
	_, err = c.ORM.Workpod.UpdateOne(pod).SetWorkpodState(domain.WorkpodStateDeleted).Save(ctx)
	require.NoError(t, err)
	_, err = c.ORM.Catalog.UpdateOne(cat).SetCatalogState(domain.CatalogStateDeleted).Save(ctx)
	require.NoError(t, err)
	_, err = c.Repository.DocumentRepository.MarkDeleted(ctx, owner.ID, []uuid.UUID{name.UUID})
	require.NoError(t, err)
	_, err = c.Repository.DocumentRepository.SaveNote(ctx, owner.ID, body.UUID, body.Version, "Changed", "nothing here")
	require.NoError(t, err)
	results, err = search.Search(ctx, owner.ID, "lith", nil, 8)
	require.NoError(t, err)
	assert.Empty(t, results)
	results, err = search.Search(ctx, owner.ID, "", nil, 8)
	require.NoError(t, err)
	assert.Empty(t, results)
}

// Source text search uses the same literal phrase and short-name fallback, together with all source filters.
func TestDocuments_SearchWithinSources(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx := t.Context()
	link, err := c.ORM.Document.Create().SetUser(owner).SetDocumentType(domain.DocumentTypeLink).SetTitle("Photolithography").Save(ctx)
	require.NoError(t, err)
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Notebook", Content: "Photolithography NEAR x*y"})
	require.NoError(t, err)
	cat, err := c.ORM.Catalog.Create().SetUser(owner).SetName("Filed").Save(ctx)
	require.NoError(t, err)
	tag, err := c.ORM.Tag.Create().SetUser(owner).SetName("Tagged").Save(ctx)
	require.NoError(t, err)
	_, err = c.ORM.DocumentToCatalog.Create().SetCatalog(cat).SetDocument(link).Save(ctx)
	require.NoError(t, err)
	_, err = c.ORM.DocumentToTag.Create().SetTag(tag).SetDocument(link).Save(ctx)
	require.NoError(t, err)
	for _, tc := range []struct {
		filter domain.DocumentFilter
		want   []string
	}{
		{domain.DocumentFilter{Text: "lith"}, []string{note.Title, link.Title}},
		{domain.DocumentFilter{Text: "lith", CatalogID: cat.ID}, []string{link.Title}},
		{domain.DocumentFilter{Text: "lith", TagID: tag.ID}, []string{link.Title}},
		{domain.DocumentFilter{Text: "lith", Unsorted: true}, []string{note.Title}},
		{domain.DocumentFilter{Text: "lith", WithoutTags: true}, []string{note.Title}},
		{domain.DocumentFilter{Text: "li"}, []string{link.Title}},
		{domain.DocumentFilter{Text: "NEAR"}, []string{note.Title}},
		{domain.DocumentFilter{Text: "x*y"}, []string{note.Title}},
		{domain.DocumentFilter{Text: `"`}, []string{}},
	} {
		found, err := c.Repository.DocumentRepository.GetDocuments(ctx, owner.ID, tc.filter)
		require.NoError(t, err)
		assert.Equal(t, tc.want, titles(found))
		counts, err := c.Repository.DocumentRepository.CountDocuments(ctx, owner.ID, tc.filter)
		require.NoError(t, err)
		assert.Equal(t, len(tc.want), counts.Total())
		found, err = c.Repository.DocumentRepository.GetDocuments(ctx, other.ID, tc.filter)
		require.NoError(t, err)
		assert.Empty(t, found)
	}
}

func TestSearch_NullTitleAndUnicodeNames(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	link, err := c.Repository.DocumentRepository.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://ecole.example.invalid/"})
	require.NoError(t, err)
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "École", Content: "ecole"})
	require.NoError(t, err)
	hits, err := c.Repository.SearchRepository.Search(ctx, owner.ID, "ecole", nil, 8)
	require.NoError(t, err)
	require.Len(t, hits, 2)
	assert.ElementsMatch(t, []uuid.UUID{link.UUID, note.UUID}, []uuid.UUID{hits[0].UUID, hits[1].UUID})
	for _, text := range []string{"É", "é", "éco"} {
		hits, err = c.Repository.SearchRepository.Search(ctx, owner.ID, text, nil, 8)
		require.NoError(t, err)
		require.Len(t, hits, 1, text)
		assert.Equal(t, note.UUID, hits[0].UUID)
		found, err := c.Repository.DocumentRepository.GetDocuments(ctx, owner.ID, domain.DocumentFilter{Text: text})
		require.NoError(t, err)
		require.Len(t, found, 1, text)
		assert.Equal(t, note.UUID, found[0].UUID)
	}
	// A short name match must precede even many newer body-only matches before the group's limit is applied.
	for range 10 {
		_, err = c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Other", Content: "école école école"})
		require.NoError(t, err)
	}
	hits, err = c.Repository.SearchRepository.Search(ctx, owner.ID, "éco", nil, 1)
	require.NoError(t, err)
	require.Len(t, hits, 1)
	assert.Equal(t, note.UUID, hits[0].UUID)
}

// Final sigma and medial sigma must stay equivalent on each side of the trigram boundary and in ranking.
func TestSearch_GreekSigmaAcrossShortBoundary(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx := t.Context()
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "ΚΟΣΜΟΣ", Content: strings.Repeat("padding ", 1000)})
	require.NoError(t, err)
	for _, text := range []string{"ΟΣ", "οσ", "ος", "ΜΟΣ", "μοσ", "μος"} {
		t.Run(text, func(t *testing.T) {
			hits, err := c.Repository.SearchRepository.Search(ctx, owner.ID, text, nil, 8)
			require.NoError(t, err)
			assert.Len(t, hits, 1, "palette")
			found, err := c.Repository.DocumentRepository.GetDocuments(ctx, owner.ID, domain.DocumentFilter{Text: text})
			require.NoError(t, err)
			assert.Len(t, found, 1, "source")
			counts, err := c.Repository.DocumentRepository.CountDocuments(ctx, owner.ID, domain.DocumentFilter{Text: text})
			require.NoError(t, err)
			assert.Equal(t, 1, counts.Total())
			hits, err = c.Repository.SearchRepository.Search(ctx, other.ID, text, nil, 8)
			require.NoError(t, err)
			assert.Empty(t, hits)
		})
	}
	_, err = c.ORM.Document.Create().SetUser(owner).SetDocumentType(domain.DocumentTypeLink).SetTitle("Other").SetDescription("ΚΟΣΜΟΣ").Save(ctx)
	require.NoError(t, err)
	for range 10 {
		_, err = c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Other", Content: "ΚΟΣΜΟΣ"})
		require.NoError(t, err)
	}
	for _, text := range []string{"μος", "μοσ"} {
		hits, err := c.Repository.SearchRepository.Search(ctx, owner.ID, text, nil, 1)
		require.NoError(t, err)
		require.Len(t, hits, 2, "one result from each document group")
		assert.Equal(t, note.UUID, hits[0].UUID, "a name match precedes a body match, including across groups")
	}
}

func TestSearch_SimpleFoldingAgreesWithTrigrams(t *testing.T) {
	for _, tc := range []struct{ title, short, long string }{
		{"École", "éc", "éco"},
		{"ΚΟΣΜΟΣ", "ος", "μος"},
		{"KELVIN", "ke", "kel"},
		{"ſeed", "se", "see"},
		{"ΜΙΚΡΟ", "µι", "µικ"},
		{"Straße", "ße", "aße"},
	} {
		t.Run(tc.title, func(t *testing.T) {
			c, owner, _ := twoUsers(t)
			_, err := c.Repository.DocumentRepository.CreateNote(t.Context(), owner.ID, domain.NoteParams{Title: tc.title})
			require.NoError(t, err)
			for _, query := range []string{tc.short, tc.long} {
				hits, err := c.Repository.SearchRepository.Search(t.Context(), owner.ID, query, nil, 8)
				require.NoError(t, err)
				assert.Len(t, hits, 1, query)
				found, err := c.Repository.DocumentRepository.GetDocuments(t.Context(), owner.ID, domain.DocumentFilter{Text: query})
				require.NoError(t, err)
				assert.Len(t, found, 1, query)
			}
		})
	}
}

// The index and Go use different Unicode tables. Names must remain candidates regardless of query length.
func TestSearch_GeorgianCandidatesKeepScopeAndCounts(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx := t.Context()
	title := "ᲗᲑᲘᲚᲘᲡᲘ"
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: title})
	require.NoError(t, err)
	link, err := c.ORM.Document.Create().SetUser(owner).SetDocumentType(domain.DocumentTypeLink).SetTitle(title).Save(ctx)
	require.NoError(t, err)
	catalog, err := c.ORM.Catalog.Create().SetUser(owner).SetName(title).Save(ctx)
	require.NoError(t, err)
	pod, err := c.ORM.Workpod.Create().SetUser(owner).SetName(title).Save(ctx)
	require.NoError(t, err)
	tag, err := c.ORM.Tag.Create().SetUser(owner).SetName("Tagged").Save(ctx)
	require.NoError(t, err)
	_, err = c.ORM.DocumentToCatalog.Create().SetDocument(note).SetCatalog(catalog).Save(ctx)
	require.NoError(t, err)
	_, err = c.ORM.DocumentToTag.Create().SetDocument(note).SetTag(tag).Save(ctx)
	require.NoError(t, err)
	for _, query := range []string{"თბ", "თბი", "თბილისი", "ᲗᲑᲘ"} {
		hits, err := c.Repository.SearchRepository.Search(ctx, owner.ID, query, nil, 1)
		require.NoError(t, err)
		assert.Len(t, hits, 4, query)
		for _, filter := range []domain.DocumentFilter{{}, {Type: domain.DocumentTypeNote}, {Type: domain.DocumentTypeLink}, {CatalogID: catalog.ID}, {TagID: tag.ID}, {WithoutTags: true}, {Unsorted: true}} {
			filter.Text = query
			count := 1
			if filter.Type == "" && filter.CatalogID == 0 && filter.TagID == 0 && !filter.WithoutTags && !filter.Unsorted {
				count = 2
			}
			found, err := c.Repository.DocumentRepository.GetDocuments(ctx, owner.ID, filter)
			require.NoError(t, err)
			assert.Len(t, found, count, query)
			counts, err := c.Repository.DocumentRepository.CountDocuments(ctx, owner.ID, filter)
			require.NoError(t, err)
			// Counts intentionally include both document types, irrespective of the selected type tab.
			total := count
			if filter.Type != "" {
				total = 2
			}
			assert.Equal(t, total, counts.Total(), query)
			found, err = c.Repository.DocumentRepository.GetDocuments(ctx, other.ID, filter)
			require.NoError(t, err)
			assert.Empty(t, found)
		}
		hits, err = c.Repository.SearchRepository.Search(ctx, other.ID, query, nil, 8)
		require.NoError(t, err)
		assert.Empty(t, hits)
	}
	_, err = c.Repository.DocumentRepository.MarkDeleted(ctx, owner.ID, []uuid.UUID{note.UUID})
	require.NoError(t, err)
	_, err = c.ORM.Catalog.UpdateOne(catalog).SetCatalogState(domain.CatalogStateDeleted).Save(ctx)
	require.NoError(t, err)
	_, err = c.ORM.Workpod.UpdateOne(pod).SetWorkpodState(domain.WorkpodStateDeleted).Save(ctx)
	require.NoError(t, err)
	hits, err := c.Repository.SearchRepository.Search(ctx, owner.ID, "თბილისი", nil, 8)
	require.NoError(t, err)
	require.Len(t, hits, 1)
	assert.Equal(t, link.UUID, hits[0].UUID)
}

func TestSearch_GeorgianNamePrecedesIndexedBodyAtGroupLimit(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "ᲗᲑᲘᲚᲘᲡᲘ"})
	require.NoError(t, err)
	for range 12 {
		_, err = c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Other", Content: "თბილისი"})
		require.NoError(t, err)
	}
	hits, err := c.Repository.SearchRepository.Search(ctx, owner.ID, "თბილისი", nil, 1)
	require.NoError(t, err)
	require.Len(t, hits, 1)
	assert.Equal(t, note.UUID, hits[0].UUID, "a folded name wins even when the index supplies many body-only hits")
	counts, err := c.Repository.DocumentRepository.CountDocuments(ctx, owner.ID, domain.DocumentFilter{Text: "თბილისი"})
	require.NoError(t, err)
	assert.Equal(t, 13, counts.Total(), "a title and index hit must not be counted twice")
}
