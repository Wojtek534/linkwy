package services_test

import (
	"encoding/json"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/data"
	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestTemplates_SelectionAndAtomicity(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	_, err := c.ORM.User.Update().Where(user.ID(owner)).SetIsFirstLogin(true).Save(ctx)
	require.NoError(t, err)
	groups := c.Templates.Groups(false)
	tags := c.Templates.Groups(true)
	require.Len(t, groups, 8)
	require.Len(t, tags, 1)
	rules := 0
	for _, g := range append(groups, tags...) {
		for _, item := range g.Items {
			rules += len(item.Rules)
		}
	}
	assert.Equal(t, 282, rules)
	choices := []string{groups[0].Items[0].ID, groups[0].Items[1].ID, tags[0].Items[0].ID, tags[0].Items[1].ID, tags[0].Items[2].ID}
	require.Error(t, c.Templates.Apply(ctx, owner, []string{"../../invalid"}))
	assert.Zero(t, c.ORM.Catalog.Query().CountX(ctx))
	_, err = c.Database.DB.ExecContext(ctx, "CREATE TRIGGER reject_template_rule BEFORE INSERT ON rules BEGIN SELECT RAISE(FAIL,'forced template failure'); END")
	require.NoError(t, err)
	require.Error(t, c.Templates.Apply(ctx, owner, choices))
	assert.Zero(t, c.ORM.Catalog.Query().CountX(ctx))
	assert.Zero(t, c.ORM.Tag.Query().CountX(ctx))
	assert.True(t, c.ORM.User.GetX(ctx, owner).IsFirstLogin)
	_, err = c.Database.DB.ExecContext(ctx, "DROP TRIGGER reject_template_rule")
	require.NoError(t, err)
	require.NoError(t, c.Templates.Apply(ctx, owner, choices))
	assert.Equal(t, 3, c.ORM.Catalog.Query().CountX(ctx), "one root and only two chosen child catalogs")
	assert.Equal(t, 3, c.ORM.Tag.Query().CountX(ctx))
	assert.False(t, c.ORM.User.GetX(ctx, owner).IsFirstLogin)
	count := c.ORM.Rule.Query().CountX(ctx)
	expected := 0
	for _, g := range append(groups, tags...) {
		for _, item := range g.Items {
			for _, id := range choices {
				if item.ID == id {
					expected += len(item.Rules)
				}
			}
		}
	}
	assert.Equal(t, expected, count)
	require.NoError(t, c.Templates.Apply(ctx, owner, choices))
	assert.Equal(t, 3, c.ORM.Catalog.Query().CountX(ctx))
	assert.Equal(t, 3, c.ORM.Tag.Query().CountX(ctx))
	assert.Equal(t, count, c.ORM.Rule.Query().CountX(ctx))
	// The dispatcher is not started: saving queues the fetch but makes no external request.
	linkID, err := c.Links.Save(ctx, owner, "https://dropbox.com/reference", domain.DocumentSourceDefault)
	require.NoError(t, err)
	catalogs, err := c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, owner, linkID)
	require.NoError(t, err)
	require.Len(t, catalogs, 1)
	assert.Equal(t, "Cloud Storage", catalogs[0].Name)
}

func TestTemplates_RejectInvalidDataAtStartup(t *testing.T) {
	fixture := fstest.MapFS{}
	require.NoError(t, fs.WalkDir(data.Files, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		body, err := fs.ReadFile(data.Files, path)
		if err != nil {
			return err
		}
		fixture[path] = &fstest.MapFile{Data: body}
		return nil
	}))
	_, err := services.NewTemplates(fixture, nil)
	require.NoError(t, err)
	path := "templates/catalogs/productivity.json"
	original := append([]byte{}, fixture[path].Data...)
	var changed map[string]any
	require.NoError(t, json.Unmarshal(original, &changed))
	changed["color"] = "not-a-colour"
	body, err := json.Marshal(changed)
	require.NoError(t, err)
	fixture[path] = &fstest.MapFile{Data: body}
	_, err = services.NewTemplates(fixture, nil)
	require.Error(t, err)
	fixture[path] = &fstest.MapFile{Data: []byte(strings.Replace(string(original), "dropbox.com", "dropbox.com/path", 1))}
	_, err = services.NewTemplates(fixture, nil)
	require.Error(t, err)
}

func TestTemplates_RejectNormalizedEmptyRule(t *testing.T) {
	fixture := fstest.MapFS{}
	require.NoError(t, fs.WalkDir(data.Files, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		body, err := fs.ReadFile(data.Files, path)
		if err != nil {
			return err
		}
		fixture[path] = &fstest.MapFile{Data: []byte(strings.Replace(string(body), "dropbox.com", "www.", 1))}
		return nil
	}))
	_, err := services.NewTemplates(fixture, nil)
	require.Error(t, err)
}
