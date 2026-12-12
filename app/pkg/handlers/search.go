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
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const paletteID = "library-search"

// Search answers the palette with the current user's live indexed objects.
type Search struct {
	repository adapter.SearchRepository
	renderer   *services.Renderer
}

func init() { Register(new(Search)) }

// Init takes the shared search store and renderer.
func (h *Search) Init(c *services.Container) error {
	h.repository = c.Repository.SearchRepository
	h.renderer = c.Renderer
	return nil
}

// Routes returns the user-guarded palette endpoint.
func (h *Search) Routes() []Route {
	return []Route{{Method: http.MethodGet, Path: "/search", Name: routenames.Search, Guard: GuardUser, Handler: h.Results}}
}

// Results prints at most eight hits in each of Links, Notes, Catalogs and Workpods.
func (h *Search) Results(ctx echo.Context) error {
	text := strings.TrimSpace(domain.Clip(ctx.QueryParam("q"), 500))
	results := webcomponents.PaletteResults{Empty: "Nothing matches “" + text + "”."}
	if text == "" {
		results.Empty = "Type a word of a name, a description or an address."
	}
	found, err := h.repository.Search(ctx.Request().Context(), contextx.User(ctx).ID, text, nil, 8)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	groups := []webcomponents.PaletteGroup{
		{ID: "search-links", Title: "Links"}, {ID: "search-notes", Title: "Notes"},
		{ID: "search-catalogs", Title: "Catalogs"}, {ID: "search-workpods", Title: "Workpods"},
	}
	for _, hit := range found {
		group, item := searchItem(ctx, hit)
		groups[group].Items = append(groups[group].Items, item)
	}
	for _, group := range groups {
		if len(group.Items) > 0 {
			results.Groups = append(results.Groups, group)
		}
	}
	if err := h.renderer.RenderPart(ctx, "palette-results", results); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

func searchItem(ctx echo.Context, hit domain.SearchResult) (int, webcomponents.PaletteResult) {
	item := webcomponents.PaletteResult{ID: "search-" + string(hit.Kind) + "-" + hit.UUID.String(), Label: hit.Title, Color: string(hit.Color)}
	switch hit.Kind {
	case domain.SearchKindCatalog:
		item.Icon, item.Href = iconCatalog, address(ctx, routenames.LibraryCatalog, hit.UUID)
		return 2, item
	case domain.SearchKindWorkpod:
		item.Icon, item.Href = iconWorkpod, address(ctx, routenames.Workpod, hit.UUID)
		item.Label = named(item.Label, "Untitled workpod")
		return 3, item
	case domain.SearchKindDocument:
		if hit.DocumentType == domain.DocumentTypeNote {
			item.Icon, item.Href = iconNote, address(ctx, routenames.Note, hit.UUID)
			item.Label = named(item.Label, untitledNote)
			return 1, item
		}
		item.Icon, item.Href, item.Meta = iconLink, address(ctx, routenames.Link, hit.UUID), hit.Domain
		item.Label = named(item.Label, hit.Domain)
		return 0, item
	default:
		return 0, item
	}
}

// sourceSearch assembles existing Field and Button components in a GET form on the source's page.
type sourceSearch struct {
	Action string
	Field  *webcomponents.Field
	Submit *webcomponents.Button
	Hidden []webcomponents.FormHidden
	Clear  *webcomponents.Link
}

func searchOf(ctx echo.Context, text, source string) *sourceSearch {
	search := &sourceSearch{Action: ctx.Request().URL.Path, Field: webcomponents.NewField("q", "Search names, descriptions and addresses in "+source).WithType(webcomponents.FieldSearch).WithValue(text), Submit: webcomponents.NewButton("Search").AsSubmit("", "")}
	for key, values := range ctx.QueryParams() {
		if key == "q" || key == queryPage || key == "result" || key == "item" || key == "highlight" {
			continue
		}
		for _, value := range values {
			search.Hidden = append(search.Hidden, webcomponents.FormHidden{Name: key, Value: value})
		}
	}
	if text != "" {
		search.Clear = webcomponents.NewLink("Clear search", withQuery(ctx, "q", ""))
	}
	return search
}
