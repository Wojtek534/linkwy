package handlers

import (
	"net/http"
	"slices"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// IconChoice serves the authenticated account's drawing search as an existing picker part.
type IconChoice struct {
	icons    *services.IconPacks
	renderer *services.Renderer
}

func init() { Register(new(IconChoice)) }

// Init takes the request-aware pack store and renderer.
func (h *IconChoice) Init(c *services.Container) error {
	h.icons, h.renderer = c.IconPacks, c.Renderer
	return nil
}

// Routes returns the drawing search, guarded like the object forms.
func (h *IconChoice) Routes() []Route {
	return []Route{{Method: http.MethodGet, Path: "/icon-choice", Name: routenames.IconChoice, Guard: GuardUser, Handler: h.Search}}
}

// Search prints only this account's matching drawing names. Recents stay in its browser.
func (h *IconChoice) Search(ctx echo.Context) error {
	names, sources := objectIconNames(ctx, h.icons)
	query := strings.ToLower(strings.TrimSpace(domain.Clip(ctx.QueryParam("q"), 150)))
	var matches []string
	for _, name := range names {
		if strings.Contains(strings.ReplaceAll(strings.ToLower(name), "-", " "), strings.ReplaceAll(query, "-", " ")) {
			matches = append(matches, name)
		}
	}
	picker := webcomponents.NewIconPicker("icon-choice", "icon", "Icon", matches, "").WithPacks(sources)
	if err := h.renderer.RenderPart(ctx, webcomponents.KindIconPicker, picker); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

func addIconPicker(ctx echo.Context, icons *services.IconPacks, asked *webcomponents.Form, drawing, emoji, name, color, fallback, message string) {
	names, sources := objectIconNames(ctx, icons)
	current := drawing
	if emoji != "" {
		current = strings.TrimSpace(emoji)
	}
	if err := (domain.IconParams{Icon: current}).Validate(); err != nil {
		current = ""
	}
	picker := webcomponents.NewIconPicker("field-icon", "icon", "Icon", names, current).WithPacks(sources).AsFolded().WithColor(color).WithPreview(named(name, "New object"), fallback)
	asked.Add(webcomponents.KindIconPicker, picker)
	if message != "" {
		asked.Add(webcomponents.KindMessage, webcomponents.NewMessage("Icon", message).WithVariant(webcomponents.MessageDanger))
		asked.Errors = append(asked.Errors, webcomponents.FormError{ID: picker.EmojiID(), Message: message})
	}
}

// objectIconNames leaves the interface pack intact while excluding drawings the object's field cannot hold.
func objectIconNames(ctx echo.Context, icons *services.IconPacks) ([]string, map[string]string) {
	names, sources := icons.Names(ctx)
	names = slices.DeleteFunc(names, func(name string) bool { return (domain.IconParams{Icon: name}).Validate() != nil })
	return names, sources
}
