package handlers

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestStart_ChooseTemplatesAndFinish(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx := t.Context()
	_, err := c.ORM.User.Update().Where(user.ID(c.LocalUser.ID)).SetIsFirstLogin(true).Save(ctx)
	require.NoError(t, err)
	get := func(path string) *tests.Response { return tests.NewRequest(t, router, path).Do() }
	response := get("/library")
	require.Equal(t, http.StatusSeeOther, response.Code)
	assert.Equal(t, "/start", response.Header().Get("Location"))
	welcome := get("/start")
	assert.Equal(t, 1, welcome.Document().Find("main h1").Length())
	assert.Contains(t, welcome.Body.String(), "Start with an empty library")
	assert.Zero(t, welcome.Document().Find(".lw-shell,.lw-bottombar,.lw-titlebar").Length(), "the selected creator stands alone so fixed phone actions stay reachable")
	next := post(t, router, "/start?step=0", url.Values{"action": {"next"}})
	require.Equal(t, http.StatusSeeOther, next.Code)
	catalogs := get(next.Header().Get("Location"))
	assert.Equal(t, 8, catalogs.Document().Find("[data-part=group]").Length())
	assert.Equal(t, 8, catalogs.Document().Find("[data-part=group]>details.lw-fold").Length())
	selected := url.Values{"catalog": {"productivity.0", "productivity.1"}, "action": {"next"}}
	tags := post(t, router, "/start?step=1", selected)
	require.Equal(t, http.StatusSeeOther, tags.Code)
	tagPage := get(tags.Header().Get("Location"))
	assert.Equal(t, 1, tagPage.Document().Find("main h1").Length())
	assert.Equal(t, 8, tagPage.Document().Find("input[name=tag]").Length())
	back := tagPage.Document().Find("a").FilterFunction(func(_ int, s *goquery.Selection) bool { return s.Text() == "Back" }).AttrOr("href", "")
	revisited := get(back)
	assert.Equal(t, 2, revisited.Document().Find("input[name=catalog][checked]").Length())
	assert.NotContains(t, revisited.Document().Find("form[data-creator]").AttrOr("action", ""), "catalog=", "old checked values must not also be submitted by the query")
	done := post(t, router, tags.Header().Get("Location"), url.Values{"tag": {"tags.0", "tags.1", "tags.2"}, "action": {"next"}})
	require.Equal(t, http.StatusSeeOther, done.Code)
	assert.Equal(t, "/library", done.Header().Get("Location"))
	assert.Equal(t, http.StatusOK, get("/library").Code)
	assert.Equal(t, 3, c.ORM.Catalog.Query().CountX(ctx))
	assert.Equal(t, 3, c.ORM.Tag.Query().CountX(ctx))
	assert.False(t, c.ORM.User.GetX(ctx, c.LocalUser.ID).IsFirstLogin)
	assert.Contains(t, get("/settings/import-export").Body.String(), "Choose catalog and tag templates")
}

func TestStart_EmptyAndTamperedSelection(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx := t.Context()
	_, err := c.ORM.User.Update().Where(user.ID(c.LocalUser.ID)).SetIsFirstLogin(true).Save(ctx)
	require.NoError(t, err)
	bad := post(t, router, "/start?step=2&catalog=../../templates", url.Values{"action": {"next"}})
	assert.Equal(t, http.StatusBadRequest, bad.Code)
	assert.True(t, c.ORM.User.GetX(ctx, c.LocalUser.ID).IsFirstLogin)
	assert.Zero(t, c.ORM.Catalog.Query().CountX(ctx))
	skipped := post(t, router, "/start?step=0", url.Values{"action": {"empty"}})
	require.Equal(t, http.StatusSeeOther, skipped.Code)
	assert.False(t, c.ORM.User.GetX(ctx, c.LocalUser.ID).IsFirstLogin)
	assert.Zero(t, c.ORM.Catalog.Query().CountX(ctx))
	assert.Zero(t, c.ORM.Tag.Query().CountX(ctx))
	assert.Equal(t, http.StatusOK, tests.NewRequest(t, router, "/library").Do().Code)
	assert.Equal(t, http.StatusOK, tests.NewRequest(t, router, "/start").Do().Code, "templates stay reachable deliberately")
}
