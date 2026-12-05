package handlers

import (
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestBackups_RestoreRequiresPreviewedContent(t *testing.T) {
	for _, edition := range []domain.Edition{domain.EditionDesktop, domain.EditionServer} {
		for _, changeCounts := range []bool{false, true} {
			name := string(edition) + " same counts"
			if changeCounts {
				name = string(edition) + " changed counts"
			}
			t.Run(name, func(t *testing.T) {
				router, c, _ := newRouter(t, edition)
				ctx := t.Context()
				owner := c.LocalUser
				var cookie *http.Cookie
				if edition == domain.EditionServer {
					c.Config.Backup.Dir = t.TempDir()
					var err error
					owner, err = c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
					require.NoError(t, err)
					cookie = signIn(t, c, owner)
				} else {
					require.NoError(t, c.Repository.UserSettingRepository.SetBackupDir(ctx, owner.ID, t.TempDir()))
				}
				note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Original", Content: "One"})
				require.NoError(t, err)
				require.NoError(t, c.Backups.BackUpNow(ctx, owner.ID))
				files, err := c.Backups.List(ctx, owner.ID)
				require.NoError(t, err)
				require.Len(t, files, 1)
				path := backupsPath + "/" + files[0].Name + "/restore"
				request := func() *tests.Request {
					r := tests.NewRequest(t, router, path)
					if cookie != nil {
						r = r.Host(serverHost).Cookie(cookie)
					}
					return r
				}
				preview := request().Do()
				require.Equal(t, http.StatusOK, preview.Code, preview.Body.String())
				fields := backupConfirmationFields(t, preview.Body.String())
				expectedRestored := 1
				if changeCounts {
					_, err = c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "New backup note", Content: "Two"})
					require.NoError(t, err)
					expectedRestored = 2
				} else {
					require.NoError(t, c.ORM.Document.UpdateOne(note).SetContent("Changed with equal counts").Exec(ctx))
				}
				require.NoError(t, c.Backups.BackUpNow(ctx, owner.ID))
				_, err = c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Live only", Content: "Keep until the new backup is confirmed"})
				require.NoError(t, err)
				response := request().Header("Sec-Fetch-Site", sameOrigin).Post(fields).Do()
				require.Equal(t, http.StatusSeeOther, response.Code, response.Body.String())
				assert.Equal(t, path, response.Header().Get("Location"))
				assert.Equal(t, expectedRestored+1, c.ORM.Document.Query().CountX(ctx), "stale confirmation must not change the live library")
				copies, err := filepath.Glob(filepath.Join(c.DataDir, "linkwy.db.bak-*"))
				require.NoError(t, err)
				assert.Empty(t, copies, "stale confirmation must not make a copy or begin restore")
				preview = request().Do()
				require.Equal(t, http.StatusOK, preview.Code)
				fresh := backupConfirmationFields(t, preview.Body.String())
				response = request().Header("Sec-Fetch-Site", sameOrigin).Post(fresh).Do()
				require.Equal(t, http.StatusOK, response.Code, response.Body.String())
				assert.Equal(t, expectedRestored, c.ORM.Document.Query().CountX(ctx))
			})
		}
	}
}

func backupConfirmationFields(t *testing.T, page string) url.Values {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	require.NoError(t, err)
	values := url.Values{}
	doc.Find(`form input[type="hidden"]`).Each(func(_ int, s *goquery.Selection) { values.Set(s.AttrOr("name", ""), s.AttrOr("value", "")) })
	return values
}
