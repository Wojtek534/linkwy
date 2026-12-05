package services

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

func TestTransfer_ImportPreviewDuplicatesRulesAndQueue(t *testing.T) {
	c := newLinksContainer(t, newTestSite(t))
	ctx, owner := t.Context(), c.LocalUser.ID
	catalog, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: "Rules", Color: domain.ColorBlue})
	require.NoError(t, err)
	_, err = c.Repository.RuleRepository.CreateRule(ctx, owner, domain.RuleParams{Pattern: "example.com", Target: domain.RuleTarget{Kind: domain.RuleTypeCatalog, UUID: catalog.UUID}})
	require.NoError(t, err)
	existing, err := c.ORM.Document.Create().SetUserID(owner).SetDocumentType(domain.DocumentTypeLink).SetURL("https://example.com/old").SetTitle("Kept").Save(ctx)
	require.NoError(t, err)
	file := domain.ImportFile{Kind: domain.ImportLinks, Documents: []domain.TransferDocument{
		{Type: domain.DocumentTypeLink, URL: "https://example.com/old", Title: "Don't overwrite", Tags: []string{"News"}, CatalogPath: []string{"Imported"}},
		{Type: domain.DocumentTypeLink, URL: "https://example.com/new", Title: "New title", Tags: []string{"news"}},
		{Type: domain.DocumentTypeLink, URL: "https://example.com/new", Title: "Duplicate"},
		{Type: domain.DocumentTypeLink, URL: "https://example.com/untitled"},
		{Type: domain.DocumentTypeLink, URL: "javascript:alert(1)"},
	}}
	plan, err := c.Transfer.Preview(ctx, owner, file)
	require.NoError(t, err)
	assert.Equal(t, 2, plan.New)
	assert.Equal(t, 2, plan.Existing)
	assert.Equal(t, 1, plan.Refused)
	assert.Equal(t, 1, plan.Tags)
	assert.Equal(t, 1, plan.Catalogs)
	assert.Equal(t, 1, c.ORM.Document.Query().CountX(ctx))
	assert.Zero(t, c.ORM.Tag.Query().CountX(ctx))
	result, err := c.Transfer.Import(ctx, owner, file)
	require.NoError(t, err)
	assert.Equal(t, plan, result.ImportPlan)
	assert.Equal(t, "Kept", c.ORM.Document.GetX(ctx, existing.ID).Title)
	assert.Equal(t, 3, c.ORM.Document.Query().CountX(ctx))
	assert.Equal(t, 1, c.ORM.Tag.Query().CountX(ctx))
	catalogs, err := c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, owner, existing.UUID)
	require.NoError(t, err)
	require.Len(t, catalogs, 1)
	assert.Equal(t, "Imported", catalogs[0].Name)
	newDoc := c.ORM.Document.Query().Where(document.URL("https://example.com/new")).OnlyX(ctx)
	catalogs, err = c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, owner, newDoc.UUID)
	require.NoError(t, err)
	require.Len(t, catalogs, 1)
	assert.Equal(t, "Rules", catalogs[0].Name)
	var count int
	require.NoError(t, c.Database.DB.QueryRowContext(ctx, "SELECT count(*) FROM backlite_tasks WHERE queue='link.fetch'").Scan(&count))
	assert.Equal(t, 1, count)
	require.NoError(t, c.Database.DB.QueryRowContext(ctx, "SELECT count(*) FROM backlite_tasks WHERE queue='site.icon'").Scan(&count))
	assert.Equal(t, 1, count)
}

func TestTransfer_ImportAtomicOnLateFailure(t *testing.T) {
	for _, table := range []string{"document_to_tags", "backlite_tasks"} {
		t.Run(table, func(t *testing.T) {
			c := newLinksContainer(t, newTestSite(t))
			ctx, owner := t.Context(), c.LocalUser.ID
			_, err := c.Database.DB.ExecContext(ctx, "CREATE TRIGGER fail_import BEFORE INSERT ON "+table+" BEGIN SELECT RAISE(FAIL,'forced import failure'); END")
			require.NoError(t, err)
			file := domain.ImportFile{Kind: domain.ImportLinks, Documents: []domain.TransferDocument{{Type: domain.DocumentTypeLink, URL: "https://example.com/", Tags: []string{"News"}, CatalogPath: []string{"Imported"}}}}
			_, err = c.Transfer.Import(ctx, owner, file)
			require.ErrorContains(t, err, "forced import failure")
			assert.Zero(t, c.ORM.Document.Query().CountX(ctx))
			assert.Zero(t, c.ORM.Catalog.Query().CountX(ctx))
			assert.Zero(t, c.ORM.Tag.Query().CountX(ctx))
			var count int
			require.NoError(t, c.Database.DB.QueryRowContext(ctx, "SELECT count(*) FROM backlite_tasks").Scan(&count))
			assert.Zero(t, count)
		})
	}
}

func TestTransfer_CatalogAndWorkpodRoundTrip(t *testing.T) {
	c := newLinksContainer(t, newTestSite(t))
	ctx, owner := t.Context(), c.LocalUser.ID
	note := domain.TransferDocument{Type: domain.DocumentTypeNote, Title: "Words", Content: "# hello\n\n*World*\n", Tags: []string{"Tag"}}
	file := domain.ImportFile{Kind: domain.ImportCatalogs, Catalogs: []domain.TransferCatalog{{Name: "Root", Color: domain.ColorBlue, Icon: "folder", Tags: []string{"Tag"}, Rules: []domain.TransferRule{{MatchType: domain.RuleMatchTypeDomain, MatchPattern: "example.com", IsActive: true}}, Subcatalogs: []domain.TransferCatalog{{Name: "Child", Color: domain.ColorRed, Documents: []domain.TransferDocument{note}}}}}}
	result, err := c.Transfer.Import(ctx, owner, file)
	require.NoError(t, err)
	assert.Equal(t, 2, result.Catalogs)
	assert.Equal(t, 1, result.Rules)
	assert.Equal(t, 1, result.Notes)
	exports := repository.NewTransferRepository(c.ORM)
	tree, err := exports.ExportCatalogs(ctx, owner)
	require.NoError(t, err)
	var output bytes.Buffer
	require.NoError(t, WriteCatalogs(&output, tree))
	read, err := ReadImport("json", bytes.NewReader(output.Bytes()), int64(output.Len()))
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)
	_, err = c.Transfer.Import(ctx, other.ID, read)
	require.NoError(t, err)
	again, err := exports.ExportCatalogs(ctx, other.ID)
	require.NoError(t, err)
	assert.Equal(t, tree.Catalogs, again.Catalogs)
	pod := domain.WorkpodFile{Name: "Work", Color: domain.ColorBlue, Icon: "folder", Documents: []domain.TransferDocument{{Type: domain.DocumentTypeHeader, Title: "Start", Order: 0}, note, {Type: domain.DocumentTypeLink, URL: "https://example.com/", Title: "Link", Order: 2}}}
	_, err = c.Transfer.Import(ctx, owner, domain.ImportFile{Kind: domain.ImportWorkpod, Workpod: &pod})
	require.NoError(t, err)
	pods, err := c.Repository.WorkpodRepository.ListWorkpods(ctx, owner)
	require.NoError(t, err)
	require.Len(t, pods, 1)
	exported, err := exports.ExportWorkpod(ctx, owner, pods[0].UUID)
	require.NoError(t, err)
	require.Len(t, exported.Documents, 3)
	assert.Equal(t, domain.DocumentTypeHeader, exported.Documents[0].Type)
	assert.Equal(t, note.Content, exported.Documents[1].Content)
	assert.Equal(t, "folder", exported.Icon)
	output.Reset()
	require.NoError(t, WriteWorkpod(&output, exported))
	read, err = ReadImport("json", bytes.NewReader(output.Bytes()), int64(output.Len()))
	require.NoError(t, err)
	_, err = c.Transfer.Import(ctx, other.ID, read)
	require.NoError(t, err)
}

func TestTransfer_SecurityReportedAndUnavailable(t *testing.T) {
	lookup := newLookupSite(t)
	c := newLinksContainer(t, lookup.Server)
	ctx, owner := t.Context(), c.LocalUser.ID
	sealed, err := c.Secrets.Seal("the user's key")
	require.NoError(t, err)
	require.NoError(t, c.Repository.UserSettingRepository.SetSafeBrowsingKey(ctx, owner, sealed))
	c.LinkSecurity.lookup = lookup.URL
	file := domain.ImportFile{Kind: domain.ImportLinks, Documents: []domain.TransferDocument{{Type: domain.DocumentTypeLink, URL: "https://example.net/harmful", Title: "Bad"}, {Type: domain.DocumentTypeLink, URL: "https://example.net/good", Title: "Good"}}}
	result, err := c.Transfer.Import(ctx, owner, file)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Refused)
	assert.Equal(t, 1, result.New)
	assert.False(t, result.Unchecked)
	lookup.lock.Lock()
	lookup.fail = true
	lookup.lock.Unlock()
	file.Documents[0].URL = "https://example.net/another"
	file.Documents = file.Documents[:1]
	result, err = c.Transfer.Import(ctx, owner, file)
	require.NoError(t, err)
	assert.True(t, result.Unchecked)
	assert.Equal(t, 1, result.New)
}

func TestTransfer_ReuseUnicodeCaseFoldedTag(t *testing.T) {
	c := newLinksContainer(t, newTestSite(t))
	ctx, owner := t.Context(), c.LocalUser.ID
	_, err := c.Repository.TagRepository.CreateTag(ctx, owner, domain.TagParams{Name: "Σ", Color: domain.ColorBlue})
	require.NoError(t, err)
	file := domain.ImportFile{Kind: domain.ImportNotes, Documents: []domain.TransferDocument{{Type: domain.DocumentTypeNote, Title: "Note", Content: "Words", Tags: []string{"ς"}}}}
	plan, err := c.Transfer.Preview(ctx, owner, file)
	require.NoError(t, err)
	assert.Zero(t, plan.Tags)
	_, err = c.Transfer.Import(ctx, owner, file)
	require.NoError(t, err)
	assert.Equal(t, 1, c.ORM.Tag.Query().CountX(ctx))
}
