package handlers

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

const (
	fieldMode       = "mode"
	messageNoMode   = "Choose System, Light or Dark."
	acceptsPageMark = "text/html"
)

// AppearanceMode keeps the mode an account shows in — the device's, light or dark — for the Mode control
// every page carries and for the Appearance page's own part.
type AppearanceMode struct {
	appearance adapter.AppearanceRepository
}

func init() {
	Register(new(AppearanceMode))
}

// Init takes what the handler needs from the container.
func (h *AppearanceMode) Init(c *services.Container) error {
	h.appearance = c.Repository.AppearanceRepository
	return nil
}

// Routes returns the handler's row of the route table.
func (h *AppearanceMode) Routes() []Route {
	return []Route{
		{Method: http.MethodPost, Path: "/settings/appearance/mode", Name: routenames.SettingsAppearanceMode, Guard: GuardUser, Handler: h.Save},
	}
}

// Save keeps the mode for the request's user. A script — the Mode control's — is answered with no content;
// a form of a page leads back to Appearance. A mode that is none of the three is refused.
func (h *AppearanceMode) Save(ctx echo.Context) error {
	mode := domain.AppearanceMode(ctx.FormValue(fieldMode))
	if !mode.IsValid() {
		return domain.NewValidationError(messageNoMode)
	}
	if err := h.appearance.SetMode(ctx.Request().Context(), contextx.User(ctx).ID, mode); err != nil {
		return domain.NewDatabaseError(err)
	}
	if strings.Contains(ctx.Request().Header.Get(echo.HeaderAccept), acceptsPageMark) {
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearance))
	}
	return ctx.NoContent(http.StatusNoContent)
}
