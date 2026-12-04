package services_test

import (
	"context"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tasks"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// It needs a real container and durable queue: saved and old links are filed, paused rules are inert, users stay isolated.
func TestRules_SaveAndQueuedApply(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	catalog, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: "Articles", Color: domain.ColorBlue})
	require.NoError(t, err)
	tag, err := c.Repository.TagRepository.CreateTag(ctx, owner, domain.TagParams{Name: "Read", Color: domain.ColorTeal})
	require.NoError(t, err)
	target := domain.RuleTarget{Kind: domain.RuleTypeCatalog, UUID: catalog.UUID}
	tagTarget := domain.RuleTarget{Kind: domain.RuleTypeTag, UUID: tag.UUID}
	active, err := c.Repository.RuleRepository.CreateRule(ctx, owner, domain.RuleParams{Target: target, Pattern: "example.com"})
	require.NoError(t, err)
	_, err = c.Repository.RuleRepository.CreateRule(ctx, owner, domain.RuleParams{Target: tagTarget, Pattern: "example.com/*"})
	require.NoError(t, err)
	id, err := c.Links.Save(ctx, owner, "https://example.com/first", domain.DocumentSourceDefault)
	require.NoError(t, err)
	link, err := c.Repository.DocumentRepository.GetDocumentByUUID(ctx, owner, id, domain.DocumentTypeLink)
	require.NoError(t, err)
	catalogs, err := c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, owner, link.UUID)
	require.NoError(t, err)
	require.Len(t, catalogs, 1, "rules run during Save before any fetch job")
	tags, err := c.Repository.TagRepository.ListTagsOfDocument(ctx, owner, link.UUID)
	require.NoError(t, err)
	require.Len(t, tags, 1)
	require.NoError(t, c.Rules.Apply(ctx, owner, link))
	catalogs, err = c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, owner, link.UUID)
	require.NoError(t, err)
	assert.Len(t, catalogs, 1, "reapplying makes no duplicate membership")
	require.NoError(t, c.Repository.RuleRepository.SetRuleActive(ctx, owner, active.UUID, false))
	paused, err := c.Links.Save(ctx, owner, "https://example.com/paused", domain.DocumentSourceDefault)
	require.NoError(t, err)
	catalogs, err = c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, owner, paused)
	require.NoError(t, err)
	assert.Empty(t, catalogs)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)
	require.Error(t, c.Rules.Apply(ctx, other.ID, link))
	foreign, err := c.Repository.DocumentRepository.CreateLink(ctx, other.ID, domain.LinkCreateParams{Address: "https://example.com/foreign"})
	require.NoError(t, err)
	old, err := c.Repository.DocumentRepository.CreateLink(ctx, owner, domain.LinkCreateParams{Address: "https://old.example/article"})
	require.NoError(t, err)
	_, err = c.Repository.RuleRepository.CreateRule(ctx, owner, domain.RuleParams{Target: target, Pattern: "old.example"})
	require.NoError(t, err)
	// The two previously queued fetches are deleted, so workers skip them without reaching the network.
	_, err = c.Repository.DocumentRepository.MarkDeleted(ctx, owner, []uuid.UUID{link.UUID, paused})
	require.NoError(t, err)
	require.NoError(t, c.Rules.Enqueue(ctx, owner))
	c.Tasks.Start(ctx)
	require.Eventually(t, func() bool {
		catalogs, err := c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, owner, old.UUID)
		return err == nil && len(catalogs) == 1
	}, 5*time.Second, 10*time.Millisecond, "the durable apply task files an old link")
	require.NoError(t, c.Tasks.Stop(ctx))
	catalogs, err = c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, other.ID, foreign.UUID)
	require.NoError(t, err)
	assert.Empty(t, catalogs)
}

// deletingCatalogs deletes an already processed link precisely between the old worker's first two pages.
type deletingCatalogs struct {
	adapter.CatalogRepository
	documents adapter.DocumentRepository
	first     uuid.UUID
	calls     int
}

// AddDocuments files normally, then shifts the live list after its fiftieth link.
func (r *deletingCatalogs) AddDocuments(ctx context.Context, userID int, target uuid.UUID, ids []uuid.UUID) error {
	if err := r.CatalogRepository.AddDocuments(ctx, userID, target, ids); err != nil {
		return err
	}
	r.calls++
	if r.calls == domain.DocumentPageSize {
		_, err := r.documents.MarkDeleted(ctx, userID, []uuid.UUID{r.first})
		return err
	}
	return nil
}

func TestRules_ApplyAllDoesNotSkipAfterDeletion(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	catalog, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: "Filed", Color: domain.ColorBlue})
	require.NoError(t, err)
	_, err = c.Repository.RuleRepository.CreateRule(ctx, owner, domain.RuleParams{Target: domain.RuleTarget{Kind: domain.RuleTypeCatalog, UUID: catalog.UUID}, Pattern: "example.invalid"})
	require.NoError(t, err)
	var ids []uuid.UUID
	for range 51 {
		link, err := c.Repository.DocumentRepository.CreateLink(ctx, owner, domain.LinkCreateParams{Address: fmt.Sprintf("https://example.invalid/%d", len(ids))})
		require.NoError(t, err)
		ids = append(ids, link.UUID)
	}
	catalogs := &deletingCatalogs{CatalogRepository: c.Repository.CatalogRepository, documents: c.Repository.DocumentRepository, first: ids[0]}
	queue, err := tasks.New(c.Database.DB, slog.Default())
	require.NoError(t, err)
	service := services.NewRules(c.Repository.RuleRepository, c.Repository.DocumentRepository, catalogs, c.Repository.TagRepository, queue)
	require.NoError(t, service.ApplyAll(ctx, owner))
	assert.Equal(t, 51, catalogs.calls)
	filed, err := c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, owner, ids[50])
	require.NoError(t, err)
	require.Len(t, filed, 1, "the untouched 51st link must not disappear behind a shifted offset")
}
