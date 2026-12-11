package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/page"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

const (
	// keyLook is where a request keeps the look it read, so that a page and its sidebar read it once.
	keyLook = "linkwy.look"
	// stampParam is the query an appearance stylesheet's address carries its stamp in: an address with it
	// names one state of the file, which a browser may keep.
	stampParam   = "v"
	snippetCSS   = ".css"
	lookStampLen = 12 // hex digits of the look's own stamp
)

// look reads how a request's user made Linkwy look and turns it into what a layout prints: the mode and
// the addresses of the stylesheets, each with the stamp of the file it names.
type look struct {
	appearance adapter.AppearanceRepository
	store      *services.AppearanceStore
	edition    domain.Edition
}

// newLook returns the reader on what the container holds.
func newLook(c *services.Container) *look {
	return &look{appearance: c.Repository.AppearanceRepository, store: c.Appearance, edition: c.Config.Edition}
}

// of returns the look of the request's user, read once a request. It never fails a page: a request for
// nobody, and an appearance that cannot be read, get Linkwy's own look, and the failure goes to the log.
func (l *look) of(ctx echo.Context) page.Look {
	if kept, ok := ctx.Get(keyLook).(page.Look); ok {
		return kept
	}
	var shown page.Look
	if owner := contextx.User(ctx); owner != nil {
		appearance, err := l.appearance.GetAppearance(ctx.Request().Context(), owner.ID)
		if err != nil {
			logx.Ctx(ctx).Error("the appearance could not be read", logx.Err(err))
		} else {
			shown = l.build(ctx, owner, appearance)
			contextx.SetIconPack(ctx, appearance.IconPack) // the renderer draws with it, and reads it here
		}
	}
	ctx.Set(keyLook, shown)
	return shown
}

// build lays out the stylesheets of an appearance in the order they apply: the theme's, where the account's
// theme is not Linkwy's own and still stands; the quick settings', where any is set; each snippet switched
// on that is still there.
func (l *look) build(ctx echo.Context, owner *ent.User, appearance *ent.UserAppearance) page.Look {
	shown := page.Look{Mode: string(appearance.Mode), Note: noteOf(appearance)}
	if appearance.Theme != domain.DefaultTheme {
		if scope, ok := l.store.Find(owner.UUID, services.AppearanceThemes, appearance.Theme); ok {
			if stamp, err := l.themeStamp(scope, appearance.Theme); err == nil {
				href := address(ctx, routenames.AppearanceThemeFile, url.PathEscape(appearance.Theme), services.ThemeStylesheet)
				shown.Stylesheets = append(shown.Stylesheets, stamped(href, stamp))
			}
		}
	}
	if quick, err := domain.QuickCSS(quickOf(appearance)); err == nil && quick != "" {
		shown.Stylesheets = append(shown.Stylesheets, stamped(address(ctx, routenames.AppearanceQuick), sumOf(quick)))
	}
	own := l.store.Own(owner.UUID)
	for _, name := range appearance.Snippets {
		if !strings.HasSuffix(name, snippetCSS) {
			continue
		}
		if stamp, err := l.cssStamp(own, services.AppearanceSnippets, name); err == nil {
			shown.Stylesheets = append(shown.Stylesheets, stamped(address(ctx, routenames.AppearanceSnippet, url.PathEscape(name)), stamp))
		}
	}
	shown.Stamp = sumOf(strings.Join(shown.Stylesheets, "\n"))
	if l.edition == domain.EditionDesktop {
		// Only the desktop's files change under a page: its user edits them in a program of their own.
		shown.Watch = address(ctx, routenames.AppearanceStamp)
	}
	return shown
}

// cssStamp versions the bounded bytes the existing reader serves, including timestamp-preserving edits.
func (l *look) cssStamp(scope services.AppearanceScope, kind services.AppearanceKind, names ...string) (string, error) {
	source, _, err := l.store.ReadFile(scope, kind, services.CSSMaxBytes, names...)
	if err != nil {
		return "", err
	}
	return sumOf(string(source)), nil
}

// themeStamp keeps the package's asset invalidation and adds the actual stylesheet content. A future
// manifest timestamp cannot conceal an edit to theme.css from a browser using immutable stylesheet URLs.
func (l *look) themeStamp(scope services.AppearanceScope, name string) (string, error) {
	pack, err := l.store.Stamp(scope, services.AppearanceThemes, name)
	if err != nil {
		return "", err
	}
	css, err := l.cssStamp(scope, services.AppearanceThemes, name, services.ThemeStylesheet)
	if err != nil {
		return "", err
	}
	return sumOf(pack + "\x00" + css), nil
}

// quickOf returns the quick settings an appearance keeps.
func quickOf(appearance *ent.UserAppearance) domain.AppearanceParams {
	params := domain.AppearanceParams{
		AccentColor:   appearance.AccentColor,
		FontInterface: appearance.FontInterface,
		FontText:      appearance.FontText,
		FontMonospace: appearance.FontMonospace,
	}
	if appearance.FontSize != nil {
		params.FontSize = *appearance.FontSize
	}
	return params
}

// stamped returns the address with the stamp of what it names.
func stamped(href, stamp string) string {
	return href + "?" + stampParam + "=" + url.QueryEscape(stamp)
}

// sumOf returns a short sum of a text, which changes when the text does.
func sumOf(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])[:lookStampLen]
}

// themes returns the themes the request's user may use, the nearest of a name first: the user's own, the
// installation's, then the program's. Each is a folder with a stylesheet a stamp can be taken of.
func (l *look) themes(ctx echo.Context) []themeFound {
	owner := contextx.User(ctx)
	if owner == nil {
		return nil
	}
	var found []themeFound
	seen := map[string]bool{}
	for _, scope := range l.store.Scopes(owner.UUID, services.AppearanceThemes) {
		entries, err := l.store.List(scope, services.AppearanceThemes)
		if err != nil {
			logx.Ctx(ctx).Warn("the themes of a folder could not be listed", logx.Err(err))
			continue
		}
		for _, entry := range entries {
			if !entry.Folder || seen[entry.Name] {
				continue
			}
			stamp, err := l.themeStamp(scope, entry.Name)
			if err != nil {
				continue
			}
			seen[entry.Name] = true
			found = append(found, themeFound{name: entry.Name, scope: scope, stamp: stamp})
		}
	}
	return found
}

// themeFound is one theme a user may use: its name, where it stands and the stamp of its files.
type themeFound struct {
	name  string
	scope services.AppearanceScope
	stamp string
}

// swatchesAddress returns the address of the stylesheet of swatches, with a stamp that moves when a theme
// is added, removed or changed.
func (l *look) swatchesAddress(ctx echo.Context) string {
	var all strings.Builder
	for _, theme := range l.themes(ctx) {
		all.WriteString(theme.name + "\x00" + theme.stamp + "\n")
	}
	return stamped(address(ctx, routenames.AppearanceSwatches), sumOf(all.String()))
}

// noteOf returns the four stored display choices, including their empty starts.
func noteOf(appearance *ent.UserAppearance) domain.NoteDisplay {
	return domain.NoteDisplay{Width: appearance.NoteWidth, Spacing: appearance.NoteSpacing, Headings: appearance.NoteHeadings, Code: appearance.NoteCode}
}
