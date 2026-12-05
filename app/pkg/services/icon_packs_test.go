package services

import (
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/data"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

const (
	packManifest = `{"name":"Outline","version":"1.0.0","author":"Me","licence":"MIT"}`
	packCatalog  = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M1 1h22v22H1z" fill="none" stroke="currentColor"/></svg>`
	packRocket   = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/></svg>`
	packHostile  = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" onload="alert(1)"><script>alert(2)</script>` +
		`<a href="https://example.com/x"><path d="M2 2h20"/></a><image href="https://example.com/p.png"/>` +
		`<foreignObject><iframe src="https://example.com/"></iframe></foreignObject>` +
		`<defs><linearGradient id="g"><stop offset="0" stop-color="red"/></linearGradient></defs>` +
		`<rect width="4" height="4" fill="url(#g)" style="background:url(https://example.com/t)"/><circle cx="12" cy="12" r="9" fill="url(https://example.com/f)"/></svg>`
)

func newPacks(t *testing.T) (*IconPacks, *AppearanceStore, *Icons) {
	t.Helper()
	store, err := NewAppearanceStore(t.TempDir(), domain.EditionServer, nil)
	require.NoError(t, err)
	builtIn, err := NewIcons(data.Files, BuiltInIconPack)
	require.NoError(t, err)
	return NewIconPacks(store, builtIn, nil), store, builtIn
}

func pack(manifest string, drawings map[string]string) []ZipEntry {
	entries := []ZipEntry{{Name: ThemeManifest, Data: []byte(manifest)}}
	for name, drawing := range drawings {
		entries = append(entries, ZipEntry{Name: name, Data: []byte(drawing)})
	}
	return entries
}

// It writes into a temporary folder: the abuse case 4 — a pack whose drawing carries a script, a handler, a
// link, a picture from elsewhere and a frame installs as its shapes alone, and prints as them.
func TestIconPacks_AHostileDrawingInstallsClean(t *testing.T) {
	packs, store, _ := newPacks(t)
	user := uuid.New()
	own := store.Own(user)

	manifest, err := packs.Install(user, own, pack(packManifest, map[string]string{"catalog.svg": packHostile, "rocket.svg": packRocket}))
	require.NoError(t, err)
	assert.Equal(t, "Outline", manifest.Name)

	kept, _, err := store.ReadFile(own, AppearanceIcons, SVGMaxBytes, "Outline", "catalog.svg")
	require.NoError(t, err)
	for _, gone := range []string{"script", "alert", "onload", "href", "example.com", "foreignObject", "iframe", "image", "style", "<a"} {
		assert.NotContains(t, string(kept), gone, "what is kept on disk")
	}
	assert.Contains(t, string(kept), `<rect width="4" height="4"`, "the shapes outside what was dropped stand")
	assert.Contains(t, string(kept), `<circle cx="12" cy="12" r="9">`, "a shape keeps all but the attribute that reached out")
	_, _, icons := packs.For(user, "Outline")
	printed, err := icons.Icon("catalog", "")
	require.NoError(t, err)
	for _, gone := range []string{"script", "alert", "onload", "href", "example.com", "iframe", "style="} {
		assert.NotContains(t, string(printed), gone, "what is printed into a page")
	}
	assert.Contains(t, string(printed), `fill="url(#lwp-`, "a reference inside the drawing stands, under the pack's prefix")
	assert.Contains(t, string(printed), `class="lw-icon"`)

	listed := packs.List(user)
	require.Len(t, listed, 1)
	assert.Equal(t, 2, listed[0].Drawings)
	assert.Equal(t, "MIT", listed[0].Manifest.Licence)
}

// It writes into a temporary folder: what is no pack is refused, and nothing of it is kept.
func TestIconPacks_InstallRefuses(t *testing.T) {
	tests := []struct {
		name     string
		manifest string
		drawings map[string]string
		wantErr  error
	}{
		{name: "a file that is no SVG", manifest: packManifest, drawings: map[string]string{"catalog.svg": packCatalog, "run.js": "alert(1)"}, wantErr: ErrIconPack},
		{name: "a stylesheet beside the drawings", manifest: packManifest, drawings: map[string]string{"catalog.svg": packCatalog, "theme.css": "a{}"}, wantErr: ErrIconPack},
		{name: "a drawing that is HTML", manifest: packManifest, drawings: map[string]string{"catalog.svg": "<html><body onload=alert(1)></body></html>"}, wantErr: ErrSVG},
		{name: "a drawing with a document type", manifest: packManifest, drawings: map[string]string{"catalog.svg": `<!DOCTYPE svg [<!ENTITY x "y">]>` + packCatalog}, wantErr: ErrSVG},
		{name: "a drawing named as no icon is", manifest: packManifest, drawings: map[string]string{"my icon.svg": packCatalog}, wantErr: ErrIconPack},
		{name: "no drawing", manifest: packManifest, drawings: nil, wantErr: ErrIconPack},
		{name: "the name of Linkwy's own pack", manifest: `{"name":"Linkwy","version":"1.0.0"}`, drawings: map[string]string{"catalog.svg": packCatalog}, wantErr: ErrIconPack},
		{name: "a name that climbs", manifest: `{"name":"../themes","version":"1.0.0"}`, drawings: map[string]string{"catalog.svg": packCatalog}, wantErr: ErrManifest},
		{name: "no manifest", manifest: "", drawings: map[string]string{"catalog.svg": packCatalog}, wantErr: ErrManifest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			packs, store, _ := newPacks(t)
			user := uuid.New()
			entries := pack(tt.manifest, tt.drawings)
			if tt.manifest == "" {
				entries = entries[1:]
			}
			_, err := packs.Install(user, store.Own(user), entries)
			require.ErrorIs(t, err, tt.wantErr)
			if errors.Is(tt.wantErr, ErrSVG) {
				require.ErrorIs(t, err, ErrIconPack, "a refused drawing refuses its pack")
			}
			assert.Empty(t, packs.List(user), "nothing of a refused pack is kept")
			listed, err := store.List(store.Own(user), AppearanceIcons)
			require.NoError(t, err)
			assert.Empty(t, listed)
		})
	}
}

// It writes into a temporary folder: a user's folder keeps so many packs and no more, and another's has its own room.
func TestIconPacks_AFolderKeepsOnlySoManyPacks(t *testing.T) {
	packs, store, _ := newPacks(t)
	user, other := uuid.New(), uuid.New()
	named := func(name string) []ZipEntry {
		return pack(`{"name":"`+name+`","version":"1.0.0"}`, map[string]string{"catalog.svg": packCatalog})
	}
	for i := range domain.AppearancePacksMax {
		_, err := packs.Install(user, store.Own(user), named(fmt.Sprintf("Pack %d", i)))
		require.NoError(t, err)
	}
	_, err := packs.Install(user, store.Own(user), named("One more"))
	require.ErrorIs(t, err, ErrAppearanceFull)
	require.ErrorIs(t, err, ErrIconPack)
	_, err = packs.Install(other, store.Own(other), named("One more"))
	require.NoError(t, err)
}

// It writes into a temporary folder: a pack is one user's, laid over Linkwy's own; a second of its name is
// refused; a pack removed falls back to Linkwy's at the next asking.
func TestIconPacks_APackIsItsUsersOverLinkwys(t *testing.T) {
	packs, store, builtIn := newPacks(t)
	first, second := uuid.New(), uuid.New()
	_, err := packs.Install(first, store.Own(first), pack(packManifest, map[string]string{"catalog.svg": packCatalog, "rocket.svg": packRocket}))
	require.NoError(t, err)
	_, err = packs.Install(first, store.Own(first), pack(packManifest, map[string]string{"catalog.svg": packCatalog}))
	require.ErrorIs(t, err, ErrIconPack, "a name already taken")

	linkwys, err := builtIn.Icon("catalog", "")
	require.NoError(t, err)
	draw := func(user uuid.UUID, in, name string) string {
		_, _, icons := packs.For(user, in)
		drawing, err := icons.Icon(name, "")
		require.NoError(t, err)
		return string(drawing)
	}
	assert.Contains(t, draw(first, "Outline", "catalog"), "M1 1h22v22H1z", "the pack in use draws its own catalog")
	assert.Equal(t, string(linkwys), draw(first, domain.DefaultIconPack, "catalog"), "on Linkwy's pack, Linkwy's catalog")
	assert.Contains(t, draw(first, domain.DefaultIconPack, "rocket"), "<circle", "a drawing Linkwy lacks is there for an object, whichever pack is in use")
	assert.Contains(t, draw(first, "Outline", "tag"), `data-icon="tag"`, "what the pack lacks is Linkwy's")
	assert.Equal(t, string(linkwys), draw(second, "Outline", "catalog"), "another user has no such pack")
	_, _, others := packs.For(second, "Outline")
	assert.False(t, others.Has("rocket"))

	key, stamp, _ := packs.For(first, "Outline")
	sameKey, sameStamp, _ := packs.For(first, "Outline")
	assert.Equal(t, key, sameKey)
	assert.Equal(t, stamp, sameStamp, "a pack that stands keeps its stamp")
	otherKey, _, _ := packs.For(first, domain.DefaultIconPack)
	assert.NotEqual(t, key, otherKey)
	builtInKey, _, _ := packs.For(second, "Outline")
	assert.Empty(t, builtInKey, "a user with no pack renders with the set every page for nobody uses")

	require.NoError(t, store.WriteFile(store.Own(first), AppearanceIcons, []byte(packHostile), "Outline", "tag.svg"))
	_, moved, _ := packs.For(first, "Outline")
	assert.NotEqual(t, stamp, moved, "a drawing put into the folder by hand moves the stamp")
	byHand := draw(first, "Outline", "tag")
	assert.NotContains(t, byHand, "script", "and is cleaned as it is loaded")
	assert.NotContains(t, byHand, "example.com")

	require.ErrorIs(t, packs.Remove(store.Own(first), "linkwy"), ErrAppearanceReadOnly)
	require.NoError(t, packs.Remove(store.Own(first), "Outline"))
	assert.Equal(t, string(linkwys), draw(first, "Outline", "catalog"), "a pack removed falls back at the next asking")
	assert.Empty(t, packs.List(first))
}

func TestIconChoice_TakesADrawingOrOneEmoji(t *testing.T) {
	tests := []struct {
		name    string
		drawing string
		emoji   string
		want    string
		wantErr bool
	}{
		{name: "a drawing", drawing: "book-open", want: "book-open"},
		{name: "none", want: ""},
		{name: "an emoji in a drawing's place", drawing: "book-open", emoji: " 🎬 ", want: "🎬"},
		{name: "a family, joined", emoji: "👨‍👩‍👧‍👦", want: "👨‍👩‍👧‍👦"},
		{name: "a flag", emoji: "🇵🇱", want: "🇵🇱"},
		{name: "a hand with its tone", emoji: "👋🏽", want: "👋🏽"},
		{name: "a drawing's name that climbs", drawing: "../logo", wantErr: true},
		{name: "a drawing's name with markup", drawing: `"><script>`, wantErr: true},
		{name: "an emoji that is markup", emoji: "<b>", wantErr: true},
		{name: "an emoji that is a word", emoji: "catalog", wantErr: true},
		{name: "an emoji that is a word of another alphabet", emoji: "книга", wantErr: true},
		{name: "an emoji with a space inside", emoji: "🎬 🎬", wantErr: true},
		{name: "an emoji too long", emoji: "🎬🎬🎬🎬🎬🎬🎬🎬🎬🎬🎬", wantErr: true},
		{name: "not UTF-8", emoji: "\xff\xfe", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := IconChoice(tt.drawing, tt.emoji)
			if tt.wantErr {
				require.ErrorIs(t, err, ErrIconChoice)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

// An emoji is printed as text in the icon's box, escaped; a name the set lacks still fails.
func TestIcons_AnEmojiIsPrintedAsText(t *testing.T) {
	_, _, builtIn := newPacks(t)
	printed, err := builtIn.Icon("🎬", "sm")
	require.NoError(t, err)
	assert.Equal(t, `<span class="lw-icon" data-size="sm" data-emoji aria-hidden="true">🎬</span>`, string(printed))
	printed, err = builtIn.Icon(`<img src=x onerror=alert(1)>é`, "")
	require.NoError(t, err)
	assert.NotContains(t, string(printed), "<img")
	_, err = builtIn.Icon("no-such-icon", "")
	require.Error(t, err)
	_, err = builtIn.Icon("", "")
	require.Error(t, err)
}
