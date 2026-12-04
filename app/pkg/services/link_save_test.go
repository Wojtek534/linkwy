package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// A rule write or queue write must fail the entire save, including earlier rules. Retrying after the
// database recovers must create one fully filed link with one fetch task, rather than hit Already saved.
func TestLinks_SaveRollsBackRulesAndQueue(t *testing.T) {
	for _, table := range []string{"document_to_tags", "backlite_tasks"} {
		t.Run(table, func(t *testing.T) {
			site := newTestSite(t)
			c := newLinksContainer(t, site)
			ctx, owner := t.Context(), c.LocalUser.ID
			catalog, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: "Filed", Color: domain.ColorBlue})
			require.NoError(t, err)
			tag, err := c.Repository.TagRepository.CreateTag(ctx, owner, domain.TagParams{Name: "Tagged", Color: domain.ColorBlue})
			require.NoError(t, err)
			for _, target := range []domain.RuleTarget{{Kind: domain.RuleTypeCatalog, UUID: catalog.UUID}, {Kind: domain.RuleTypeTag, UUID: tag.UUID}} {
				_, err = c.Repository.RuleRepository.CreateRule(ctx, owner, domain.RuleParams{Target: target, Pattern: domain.SiteOf(site.URL)})
				require.NoError(t, err)
			}
			// Table names here are fixed test cases; no request value can enter this statement.
			_, err = c.Database.DB.ExecContext(ctx, "CREATE TRIGGER fail_save BEFORE INSERT ON "+table+" BEGIN SELECT RAISE(FAIL,'forced write failure'); END")
			require.NoError(t, err)
			_, err = c.Links.Save(ctx, owner, site.URL+"/article", domain.DocumentSourceDefault)
			require.ErrorContains(t, err, "forced write failure")
			assert.Zero(t, c.ORM.Document.Query().CountX(ctx))
			assert.Zero(t, c.ORM.DocumentToCatalog.Query().CountX(ctx))
			assert.Zero(t, c.ORM.DocumentToTag.Query().CountX(ctx))
			var jobs int
			require.NoError(t, c.Database.DB.QueryRowContext(ctx, "SELECT count(*) FROM backlite_tasks").Scan(&jobs))
			assert.Zero(t, jobs)
			_, err = c.Database.DB.ExecContext(ctx, "DROP TRIGGER fail_save")
			require.NoError(t, err)
			saved, err := c.Links.Save(ctx, owner, site.URL+"/article", domain.DocumentSourceDefault)
			require.NoError(t, err)
			assert.Equal(t, 1, c.ORM.Document.Query().CountX(ctx))
			assert.Equal(t, 1, c.ORM.DocumentToCatalog.Query().CountX(ctx))
			assert.Equal(t, 1, c.ORM.DocumentToTag.Query().CountX(ctx))
			require.NoError(t, c.Database.DB.QueryRowContext(ctx, "SELECT count(*) FROM backlite_tasks WHERE queue='link.fetch'").Scan(&jobs))
			assert.Equal(t, 1, jobs)
			// Consumers that need an ORM entity load it explicitly, after Save has reported success.
			record, err := c.Repository.DocumentRepository.GetDocumentByUUID(ctx, owner, saved, domain.DocumentTypeLink)
			require.NoError(t, err)
			persisted, err := record.QueryUser().Only(ctx)
			require.NoError(t, err)
			assert.Equal(t, owner, persisted.ID)
			_, err = c.Links.Save(ctx, owner, site.URL+"/article", domain.DocumentSourceDefault)
			assert.ErrorIs(t, err, domain.ErrLinkExists)
		})
	}
}
