package handlers

import (
	"bytes"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

const (
	// cacheIcon lets a browser keep an icon for a day: a site's icon is kept once and not replaced.
	cacheIcon = "private, max-age=86400"
	// policyIcon lets an icon's answer do nothing but be drawn, whatever its bytes turn out to hold.
	policyIcon   = "default-src 'none'; sandbox"
	resourceIcon = "icon"
)

// Icon serves the icons of sites, as the rows of links show them. The bytes came from another site, so the
// answer carries the type they were found to be when they were kept, never one their site claimed, and a
// policy under which they run nothing.
type Icon struct {
	sites     adapter.SiteRepository
	documents adapter.DocumentRepository
}

func init() {
	Register(new(Icon))
}

// Init takes what the handler needs from the container.
func (h *Icon) Init(c *services.Container) error {
	h.sites = c.Repository.SiteRepository
	h.documents = c.Repository.DocumentRepository
	return nil
}

// Routes returns the handler's row of the route table.
func (h *Icon) Routes() []Route {
	return []Route{{Method: http.MethodGet, Path: "/icon/:" + paramUUID, Name: routenames.Icon, Guard: GuardUser, Handler: h.Show}}
}

// Show answers with an icon's bytes: 404 where none is kept under that id, or where the user has no live link
// on its site — an icon is kept once for every user, and shown only to those whose links show it.
func (h *Icon) Show(ctx echo.Context) error {
	id, err := objectUUID(ctx, resourceIcon)
	if err != nil {
		return err
	}
	icon, err := h.sites.GetIcon(ctx.Request().Context(), id)
	if ent.IsNotFound(err) || (err == nil && icon.Edges.Binary == nil) {
		return domain.NewNotFoundError(resourceIcon)
	}
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	has, err := h.documents.HasSite(ctx.Request().Context(), contextx.User(ctx).ID, icon.Domain)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	if !has {
		return domain.NewNotFoundError(resourceIcon)
	}
	header := ctx.Response().Header()
	header.Set(echo.HeaderContentType, icon.ContentType)
	header.Set(echo.HeaderCacheControl, cacheIcon)
	header.Set(echo.HeaderContentSecurityPolicy, policyIcon)
	header.Set(echo.HeaderXContentTypeOptions, "nosniff")
	http.ServeContent(ctx.Response(), ctx.Request(), "", time.Time{}, bytes.NewReader(icon.Edges.Binary.BinaryContent))
	return nil
}
