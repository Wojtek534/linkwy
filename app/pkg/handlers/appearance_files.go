package handlers

import (
	"bytes"
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

const (
	paramName = "name"
	paramFile = "file"

	typeCSS = "text/css; charset=utf-8"
	typeSVG = "image/svg+xml"
	extCSS  = ".css"
	extSVG  = ".svg"

	// An address with its file's stamp names one state of the file: the user's browser, and no cache
	// between, may keep it for a year.
	cacheStamped = "private, max-age=31536000, immutable"
	// An address with no stamp — a font or an image a stylesheet names — is asked again each time, and
	// answered as not changed where it is not.
	cacheUnstamped = "private, no-cache"

	resourceAppearance = "appearance file"
)

// appearanceTypes names the type of every kind of file a theme may hold and the program serves. A kind
// that is not here is not served, whatever a theme's folder holds: no page and no script among them.
var appearanceTypes = map[string]string{
	extCSS:   typeCSS,
	".woff2": "font/woff2",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".webp":  "image/webp",
	".gif":   "image/gif",
	extSVG:   typeSVG,
}

// AppearanceFiles serves the files a user's look is made of: a theme's stylesheet and what it names, a
// snippet, the stylesheet of the quick settings, and the stamp a page asks for to learn that one of them
// changed. A file is the request's user's own, the installation's or the program's, never another user's;
// its type comes from its ending, by a fixed list; and a stylesheet is scanned again as it is served, so
// one changed on disk to reach another host is refused then.
type AppearanceFiles struct {
	look  *look
	store *services.AppearanceStore
}

func init() {
	Register(new(AppearanceFiles))
}

// Init takes what the handler needs from the container.
func (h *AppearanceFiles) Init(c *services.Container) error {
	h.look = newLook(c)
	h.store = c.Appearance
	return nil
}

// Routes returns the handler's rows of the route table: each reads, and none changes anything.
func (h *AppearanceFiles) Routes() []Route {
	return []Route{
		{Method: http.MethodGet, Path: "/appearance/theme/:" + paramName + "/:" + paramFile, Name: routenames.AppearanceThemeFile, Guard: GuardUser, Handler: h.ThemeFile},
		{Method: http.MethodGet, Path: "/appearance/snippet/:" + paramName, Name: routenames.AppearanceSnippet, Guard: GuardUser, Handler: h.Snippet},
		{Method: http.MethodGet, Path: "/appearance/quick.css", Name: routenames.AppearanceQuick, Guard: GuardUser, Handler: h.Quick},
		{Method: http.MethodGet, Path: "/appearance/swatches.css", Name: routenames.AppearanceSwatches, Guard: GuardUser, Handler: h.Swatches},
		{Method: http.MethodGet, Path: "/appearance/stamp", Name: routenames.AppearanceStamp, Guard: GuardUser, Handler: h.Stamp},
	}
}

// ThemeFile sends one file of a theme the request's user may use: 404 for a theme that is not theirs, the
// installation's or the program's, for a file of a kind that is not served, and for a stylesheet the
// scanner refuses.
func (h *AppearanceFiles) ThemeFile(ctx echo.Context) error {
	theme, file := pathParam(ctx, paramName), pathParam(ctx, paramFile)
	contentType, known := appearanceTypes[strings.ToLower(path.Ext(file))]
	if !known {
		return domain.NewNotFoundError(resourceAppearance)
	}
	scope, found := h.store.Find(contextx.User(ctx).UUID, services.AppearanceThemes, theme)
	if !found {
		return domain.NewNotFoundError(resourceAppearance)
	}
	content, changed, err := h.store.ReadFile(scope, services.AppearanceThemes, limitOf(contentType), theme, file)
	if err != nil {
		return notServed(ctx, err)
	}
	return h.send(ctx, contentType, content, changed)
}

// Snippet sends one snippet of the request's user's own; no other user's and no folder's of the
// installation is a snippet's source.
func (h *AppearanceFiles) Snippet(ctx echo.Context) error {
	name := pathParam(ctx, paramName)
	if !strings.HasSuffix(name, extCSS) {
		return domain.NewNotFoundError(resourceAppearance)
	}
	own := h.store.Own(contextx.User(ctx).UUID)
	content, changed, err := h.store.ReadFile(own, services.AppearanceSnippets, services.CSSMaxBytes, name)
	if err != nil {
		return notServed(ctx, err)
	}
	return h.send(ctx, typeCSS, content, changed)
}

// Quick sends the stylesheet of the account's quick settings, written from its five checked values; with
// none set it is empty.
func (h *AppearanceFiles) Quick(ctx echo.Context) error {
	css, err := h.quick(ctx)
	if err != nil {
		return err
	}
	return h.send(ctx, typeCSS, []byte(css), time.Time{})
}

// Swatches sends the stylesheet that gives the swatch of every theme the request's user may use its three
// colours. Each colour is read from the theme's own stylesheet and written only where it is a plain
// hexadecimal one, and a theme whose stylesheet the scanner refuses, or that cannot be read, gets none.
func (h *AppearanceFiles) Swatches(ctx echo.Context) error {
	var swatches []services.NamedSwatch
	for _, theme := range h.look.themes(ctx) {
		content, _, err := h.store.ReadFile(theme.scope, services.AppearanceThemes, services.CSSMaxBytes, theme.name, services.ThemeStylesheet)
		if err != nil || services.ScanCSS(string(content)) != nil {
			continue
		}
		swatches = append(swatches, services.NamedSwatch{Name: theme.name, Swatch: services.ReadSwatch(string(content))})
	}
	return h.send(ctx, typeCSS, []byte(services.SwatchCSS(swatches)), time.Time{})
}

// Stamp says, as JSON, the stamp of the account's stylesheets and their addresses, for a page that asks
// whether a file changed under it.
func (h *AppearanceFiles) Stamp(ctx echo.Context) error {
	shown := h.look.of(ctx)
	links := shown.Stylesheets
	if links == nil {
		links = []string{}
	}
	return ctx.JSON(http.StatusOK, map[string]any{"stamp": shown.Stamp, "links": links})
}

// send answers with a file's bytes under its own type. A stylesheet is scanned first; an SVG is sent under
// a policy that lets it do nothing but be drawn.
func (h *AppearanceFiles) send(ctx echo.Context, contentType string, content []byte, changed time.Time) error {
	if contentType == typeCSS {
		if err := services.ScanCSS(string(content)); err != nil {
			logx.Ctx(ctx).Warn("a stylesheet was not served: the scanner refuses it", logx.Err(err), "path", ctx.Request().URL.Path)
			return domain.NewNotFoundError(resourceAppearance)
		}
	}
	header := ctx.Response().Header()
	header.Set(echo.HeaderContentType, contentType)
	header.Set(echo.HeaderXContentTypeOptions, "nosniff")
	if contentType == typeSVG {
		header.Set(echo.HeaderContentSecurityPolicy, policyIcon)
	}
	if ctx.QueryParam(stampParam) != "" {
		header.Set(echo.HeaderCacheControl, cacheStamped)
	} else {
		header.Set(echo.HeaderCacheControl, cacheUnstamped)
	}
	http.ServeContent(ctx.Response(), ctx.Request(), "", changed, bytes.NewReader(content))
	return nil
}

// quick returns the stylesheet of the quick settings of the request's user.
func (h *AppearanceFiles) quick(ctx echo.Context) (string, error) {
	appearance, err := h.look.appearance.GetAppearance(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return "", domain.NewDatabaseError(err)
	}
	css, err := domain.QuickCSS(quickOf(appearance))
	if err != nil {
		// The row holds a value a write would have refused: nothing is written from it.
		logx.Ctx(ctx).Warn("the quick settings were not served: a kept value is refused", logx.Err(err))
		return "", nil
	}
	return css, nil
}

// pathParam returns a part of the request's path as it was written, its percent signs resolved.
func pathParam(ctx echo.Context, name string) string {
	value, err := url.PathUnescape(ctx.Param(name))
	if err != nil {
		return "" // no name of the store's is empty: the file is not found
	}
	return value
}

// limitOf returns the most bytes a file of that type may hold to be served.
func limitOf(contentType string) int64 {
	if contentType == typeCSS {
		return services.CSSMaxBytes
	}
	return services.AppearanceFileMax
}

// notServed answers a file that could not be read as not found, whatever stood in the way; what is more
// than a file that is not there — one too large, a link out of its folder, a folder that cannot be read —
// goes to the log.
func notServed(ctx echo.Context, err error) error {
	if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, services.ErrAppearanceName) {
		logx.Ctx(ctx).Warn("an appearance file was not served", logx.Err(err), "path", ctx.Request().URL.Path)
	}
	return domain.NewNotFoundError(resourceAppearance)
}
