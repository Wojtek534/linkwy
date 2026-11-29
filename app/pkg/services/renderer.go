package services

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/page"
)

const (
	templateSuffix  = ".gohtml"
	templateParts   = "components"
	templateLayouts = "layouts"
	templatePages   = "pages"
	templateContent = "content" // the block a page's file defines and its layout prints
	templateSet     = ":set"
)

// Renderer prints pages from the templates built into the program. Every template is parsed when it is made, so
// one that does not parse stops the start and never fails a request.
type Renderer struct {
	pages map[string]*template.Template
	parts *template.Template // the components alone, for an answer that is one part of a page
}

// NewRenderer parses every template in files: each page with all the layouts and all the components, so a
// page can stand in any layout and print any component. funcs are the functions a template may call; one that
// calls any other does not parse.
func NewRenderer(files fs.FS, funcs template.FuncMap) (*Renderer, error) {
	components, err := templateNames(files, templateParts)
	if err != nil {
		return nil, err
	}
	layouts, err := templateNames(files, templateLayouts)
	if err != nil {
		return nil, err
	}
	pages, err := templateNames(files, templatePages)
	if err != nil {
		return nil, err
	}
	r := &Renderer{pages: make(map[string]*template.Template, len(pages)), parts: template.New(templateSet).Funcs(funcs)}
	for _, member := range components {
		content, err := fs.ReadFile(files, member+templateSuffix)
		if err != nil {
			return nil, fmt.Errorf("reading the template %s: %w", member, err)
		}
		if _, err := r.parts.New(member).Parse(string(content)); err != nil {
			return nil, fmt.Errorf("parsing the template %s: %w", member, err)
		}
	}
	for _, name := range pages {
		// The set has a name no file can have: a template made under the set's own name would take its place.
		set := template.New(templateSet).Funcs(funcs)
		for _, member := range slices.Concat(components, layouts, []string{name}) {
			content, err := fs.ReadFile(files, member+templateSuffix)
			if err != nil {
				return nil, fmt.Errorf("reading the template %s: %w", member, err)
			}
			if _, err := set.New(member).Parse(string(content)); err != nil {
				return nil, fmt.Errorf("parsing the template %s: %w", member, err)
			}
		}
		if set.Lookup(templateContent) == nil {
			return nil, fmt.Errorf("the template %s defines no %q block", name, templateContent)
		}
		r.pages[name] = set
	}
	return r, nil
}

// templateNames returns the templates of one folder, each by its path without the suffix.
func templateNames(files fs.FS, dir string) ([]string, error) {
	entries, err := fs.ReadDir(files, dir)
	if err != nil {
		return nil, fmt.Errorf("listing the templates in %s: %w", dir, err)
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), templateSuffix) {
			names = append(names, path.Join(dir, strings.TrimSuffix(entry.Name(), templateSuffix)))
		}
	}
	return names, nil
}

// RenderPage sends the page: whole, in its layout, or its content alone where htmx asked. The page is printed
// to the end before a byte is sent, so a template that fails midway sends an error and never half a page.
func (r *Renderer) RenderPage(ctx echo.Context, p page.Page) error {
	set, ok := r.pages[p.Name]
	if !ok {
		return fmt.Errorf("rendering %q: no such page", p.Name)
	}
	name := p.Layout
	if p.IsHTMX {
		name = templateContent
	}
	if set.Lookup(name) == nil {
		return fmt.Errorf("rendering %q: no such layout %q", p.Name, p.Layout)
	}
	var out bytes.Buffer
	if err := set.ExecuteTemplate(&out, name, p); err != nil {
		return fmt.Errorf("rendering %q: %w", p.Name, err)
	}
	status := p.StatusCode
	if status == 0 {
		return errors.New("rendering " + p.Name + ": the page has no status")
	}
	if status < http.StatusOK || status > 599 {
		return fmt.Errorf("rendering %q: %d is no status", p.Name, status)
	}
	return ctx.HTMLBlob(status, out.Bytes())
}

// RenderPart sends one part of a page — a template a component's file defines, as "autocomplete-options" —
// filled with data. It is what htmx fetches into a page that already stands.
func (r *Renderer) RenderPart(ctx echo.Context, name string, data any) error {
	if r.parts.Lookup(name) == nil {
		return fmt.Errorf("rendering %q: no component defines it", name)
	}
	var out bytes.Buffer
	if err := r.parts.ExecuteTemplate(&out, name, data); err != nil {
		return fmt.Errorf("rendering %q: %w", name, err)
	}
	return ctx.HTMLBlob(http.StatusOK, out.Bytes())
}
