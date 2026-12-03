package handlers

import (
	"io"
	"net/http"
	"path"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

const (
	paramTag = "tag"

	// An address carries the tag of the files, so what it names never changes and may be kept for a year.
	cacheForever = "public, max-age=31536000, immutable"
)

// contentTypes names the type of every kind of file the program serves. A kind that is not here is not
// served: the system's own list differs from one computer to the next, and the image has none.
var contentTypes = map[string]string{
	".css":   "text/css; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".woff2": "font/woff2",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".ico":   "image/x-icon",
}

// Static serves the files built into the program: the stylesheet, the scripts and the font.
type Static struct {
	static *services.Static
}

func init() {
	Register(new(Static))
}

// Init takes what the handler needs from the container.
func (h *Static) Init(c *services.Container) error {
	h.static = c.Static
	return nil
}

// Routes returns the handler's row of the route table. The files are open: the sign-in page and an error's
// page load them too, none of them holds anything of a user's, and their answers may be kept by any cache.
func (h *Static) Routes() []Route {
	return []Route{
		{Method: http.MethodGet, Path: "/static/:" + paramTag + "/*", Name: routenames.Static, Guard: GuardOpen, Handler: h.File},
	}
}

// File sends one file. An address with another build's tag is not found, so a page never mixes two builds.
func (h *Static) File(ctx echo.Context) error {
	name := ctx.Param("*")
	contentType, known := contentTypes[path.Ext(name)]
	if ctx.Param(paramTag) != h.static.Tag() || !known {
		return domain.NewNotFoundError("That file does not exist")
	}
	file, err := h.static.Open(name)
	if err != nil {
		return domain.NewNotFoundError("That file does not exist")
	}
	defer file.Close()
	content, ok := file.(io.ReadSeeker)
	if !ok {
		return domain.NewInternalError(nil)
	}
	header := ctx.Response().Header()
	header.Set(echo.HeaderContentType, contentType)
	header.Set(echo.HeaderCacheControl, cacheForever)
	http.ServeContent(ctx.Response(), ctx.Request(), name, time.Time{}, content)
	return nil
}
