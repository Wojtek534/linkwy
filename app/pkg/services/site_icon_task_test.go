package services

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSiteIconTask_EnsuresIconWithoutPage(t *testing.T) {
	var calls atomic.Int32
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		assert.Equal(t, "/icon", r.URL.Path)
		_, err := w.Write([]byte(pngBytes))
		assert.NoError(t, err)
	}))
	t.Cleanup(site.Close)
	c := newLinksContainer(t, site)
	ctx := t.Context()
	icons := NewSiteIcons(c.Repository.SiteRepository, newFetcher(func(netip.AddrPort) bool { return false }))
	icons.service = site.URL + "/icon?site="
	require.NoError(t, c.Repository.UserSettingRepository.SetIconService(ctx, c.LocalUser.ID, true))
	task := siteIconTask{UserID: c.LocalUser.ID, Site: "127.0.0.1:1"}
	require.NoError(t, ensureImportedSiteIcon(ctx, icons, c.Repository.UserSettingRepository, task))
	has, err := c.Repository.SiteRepository.HasIcon(ctx, task.Site)
	require.NoError(t, err)
	assert.True(t, has)
	require.NoError(t, ensureImportedSiteIcon(ctx, icons, c.Repository.UserSettingRepository, task))
	assert.Equal(t, int32(1), calls.Load())
	assert.Zero(t, c.ORM.Document.Query().CountX(ctx))
}
