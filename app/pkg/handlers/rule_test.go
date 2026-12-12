package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// It needs SQLite and real routes: rule forms, both source views, save-time filing, site creation and actions work.
func TestRule_ViewsSaveAndActions(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	catalog, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: "Articles", Color: domain.ColorBlue})
	require.NoError(t, err)
	tag, err := c.Repository.TagRepository.CreateTag(ctx, owner, domain.TagParams{Name: "Read", Color: domain.ColorTeal})
	require.NoError(t, err)
	source := "/library/catalog/" + catalog.UUID.String() + "?tab=rules"
	view := tests.NewRequest(t, router, source).Do()
	require.Equal(t, http.StatusOK, view.Code)
	assertFrame(t, view.Document(), "Articles")
	assert.Equal(t, 1, view.Document().Find(`label`).FilterFunction(func(_ int, s *goquery.Selection) bool { return s.Text() == "Pattern" }).Length())
	values := url.Values{"kind": {"catalog"}, "target": {catalog.UUID.String()}, "pattern": {"example.com"}}
	require.Equal(t, http.StatusSeeOther, post(t, router, "/rule", values).Code)
	duplicate := post(t, router, "/rule", values)
	require.Equal(t, http.StatusUnprocessableEntity, duplicate.Code)
	assert.Equal(t, "true", duplicate.Document().Find(`input[name="pattern"]`).AttrOr("aria-invalid", ""))
	assert.Contains(t, duplicate.Body.String(), "already has this pattern")
	for _, pattern := range []string{"", strings.Repeat("a", 501), strings.Repeat("é", 251), "bad pattern"} {
		values.Set("pattern", pattern)
		require.Equal(t, http.StatusUnprocessableEntity, post(t, router, "/rule", values).Code)
	}
	values.Set("kind", "tag")
	values.Set("target", tag.UUID.String())
	values.Set("pattern", "example.com/*")
	require.Equal(t, http.StatusSeeOther, post(t, router, "/rule", values).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/link", url.Values{"address": {"https://example.com/first"}}).Code)
	links, err := c.Repository.DocumentRepository.GetDocuments(ctx, owner, domain.DocumentFilter{CatalogID: catalog.ID})
	require.NoError(t, err)
	require.Len(t, links, 1, "saving a link files it with no further press")
	tags, err := c.Repository.TagRepository.ListTagsOfDocument(ctx, owner, links[0].UUID)
	require.NoError(t, err)
	require.Len(t, tags, 1)
	records, err := c.Repository.RuleRepository.ListRulesOf(ctx, owner, domain.RuleTarget{Kind: domain.RuleTypeCatalog, UUID: catalog.UUID})
	require.NoError(t, err)
	record := records[0]
	own := "/rule/" + record.UUID.String()
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/toggle", nil).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/link", url.Values{"address": {"https://example.com/paused"}}).Code)
	links, err = c.Repository.DocumentRepository.GetDocuments(ctx, owner, domain.DocumentFilter{CatalogID: catalog.ID})
	require.NoError(t, err)
	require.Len(t, links, 1, "the paused catalog rule files nothing")
	editor := tests.NewRequest(t, router, own+"/edit").Header("X-Linkwy-Dialog", "1").Do().Document()
	require.Equal(t, 1, editor.Find("dialog[data-side-panel] input[name=pattern]").Length())
	assertFrame(t, tests.NewRequest(t, router, own+"/edit").Do().Document(), "Edit rule")
	require.Equal(t, http.StatusSeeOther, post(t, router, own, url.Values{"pattern": {"changed.example/**"}}).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/toggle", nil).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/library/catalog/"+catalog.UUID.String()+"/rules/from-sites", nil).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/library/catalog/"+catalog.UUID.String()+"/rules/from-sites", nil).Code)
	records, err = c.Repository.RuleRepository.ListRulesOf(ctx, owner, domain.RuleTarget{Kind: domain.RuleTypeCatalog, UUID: catalog.UUID})
	require.NoError(t, err)
	assert.Len(t, records, 2, "creating from sites twice leaves one site rule")
	settings := tests.NewRequest(t, router, "/settings/rules").Do().Document()
	assertFrame(t, settings, "Rules")
	assert.Contains(t, settings.Find("main").Text(), "Articles")
	assert.Contains(t, settings.Find("main").Text(), "Read")
	assert.Len(t, uniqueRuleIDs(settings), settings.Find("main [id]").Length(), "no duplicate IDs across target groups")
	require.Equal(t, http.StatusSeeOther, post(t, router, "/rule/apply", url.Values{"kind": {"catalog"}, "target": {catalog.UUID.String()}}).Code)
	require.Equal(t, http.StatusOK, tests.NewRequest(t, router, own+"/delete?confirmed=1").Do().Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/delete", url.Values{"confirmed": {"1"}}).Code)
	_, err = c.Repository.RuleRepository.GetRuleByUUID(ctx, owner, record.UUID)
	assert.True(t, ent.IsNotFound(err))
	memberships, err := c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, owner, links[0].UUID)
	require.NoError(t, err)
	require.Len(t, memberships, 1, "deleting a rule leaves earlier filing in place")
}

func uniqueRuleIDs(page *goquery.Document) map[string]bool {
	ids := map[string]bool{}
	page.Find("main [id]").Each(func(_ int, s *goquery.Selection) { ids[s.AttrOr("id", "")] = true })
	return ids
}
