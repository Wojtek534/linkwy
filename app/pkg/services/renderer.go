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
	"sync"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/funcmap"
	"github.com/wojtek534/linkwy/app/pkg/page"
)

const (
	templateSuffix  = ".gohtml"
	templateParts   = "components"
	templateLayouts = "layouts"
	templatePages   = "pages"
	templateContent = "content" // the block a page's file defines and its layout prints
	// templateSetsMax is the most template sets kept at once: one an icon pack in use.
	templateSetsMax = 16
	templateSetName = ":set"
)

// PackResolver returns the icons a request draws with — the icon pack its account uses — under a key that
// names the pack and a stamp that moves when a drawing of it does. The empty key is Linkwy's own pack.
type PackResolver func(ctx echo.Context) (key, stamp string, icons funcmap.Icons)

// templateSet is every template as one icon pack draws them.
type templateSet struct {
	stamp string
	pages map[string]*template.Template
	parts *template.Template
}

// Renderer prints pages from the templates built into the program. Every template is parsed when it is made, so
// one that does not parse stops the start and never fails a request. It keeps one set of the templates for
// each icon pack in use, made from the parsed ones when the pack is first asked for and made again when the
// pack changes; a request renders with the set of its account's pack.
type Renderer struct {
	// source is the templates as parsed. It is never executed: a template that has run cannot be copied.
	source templateSet
	packs  PackResolver

	mu   sync.Mutex
	sets map[string]*templateSet // by a pack's key; the empty key is Linkwy's own pack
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
	r := &Renderer{sets: map[string]*templateSet{}}
	r.source = templateSet{pages: make(map[string]*template.Template, len(pages)), parts: template.New(templateSetName).Funcs(funcs)}
	for _, member := range components {
		content, err := fs.ReadFile(files, member+templateSuffix)
		if err != nil {
			return nil, fmt.Errorf("reading the template %s: %w", member, err)
		}
		if _, err := r.source.parts.New(member).Parse(string(content)); err != nil {
			return nil, fmt.Errorf("parsing the template %s: %w", member, err)
		}
	}
	for _, name := range pages {
		// The set has a name no file can have: a template made under the set's own name would take its place.
		set := template.New(templateSetName).Funcs(funcs)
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
		r.source.pages[name] = set
	}
	// Linkwy's own set is made now, so that a template that cannot be copied stops the start too.
	if _, err := r.set(packKeyBuiltIn, "", nil); err != nil {
		return nil, err
	}
	return r, nil
}

// UsePacks sets what tells a request's icon pack. Without it every request draws with Linkwy's own.
func (r *Renderer) UsePacks(packs PackResolver) {
	r.packs = packs
}

// of returns the templates the request renders with: the set of its account's icon pack.
func (r *Renderer) of(ctx echo.Context) (*templateSet, error) {
	if r.packs == nil {
		return r.set(packKeyBuiltIn, "", nil)
	}
	key, stamp, icons := r.packs(ctx)
	return r.set(key, stamp, icons)
}

// set returns the templates of a pack, copied from the parsed ones with the pack's icons in the place of
// Linkwy's, and copied again once the pack's stamp has moved. icons is nil for Linkwy's own pack.
func (r *Renderer) set(key, stamp string, icons funcmap.Icons) (*templateSet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if kept, ok := r.sets[key]; ok && kept.stamp == stamp {
		return kept, nil
	}
	made := &templateSet{stamp: stamp, pages: make(map[string]*template.Template, len(r.source.pages))}
	clone := func(source *template.Template) (*template.Template, error) {
		copied, err := source.Clone()
		if err != nil {
			return nil, fmt.Errorf("copying the templates for an icon pack: %w", err)
		}
		if icons != nil {
			copied.Funcs(template.FuncMap{"icon": funcmap.IconFunc(icons)})
		}
		return copied, nil
	}
	var err error
	if made.parts, err = clone(r.source.parts); err != nil {
		return nil, err
	}
	for name, source := range r.source.pages {
		if made.pages[name], err = clone(source); err != nil {
			return nil, err
		}
	}
	// A set is every template copied once: past the most kept, another pack's set makes room, and is made
	// again when its account next asks. Linkwy's own stays.
	for other := range r.sets {
		if len(r.sets) < templateSetsMax {
			break
		}
		if other != packKeyBuiltIn && other != key {
			delete(r.sets, other)
		}
	}
	r.sets[key] = made
	return made, nil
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
	templates, err := r.of(ctx)
	if err != nil {
		return err
	}
	set, ok := templates.pages[p.Name]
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
	templates, err := r.of(ctx)
	if err != nil {
		return err
	}
	if templates.parts.Lookup(name) == nil {
		return fmt.Errorf("rendering %q: no component defines it", name)
	}
	var out bytes.Buffer
	if err := templates.parts.ExecuteTemplate(&out, name, data); err != nil {
		return fmt.Errorf("rendering %q: %w", name, err)
	}
	return ctx.HTMLBlob(http.StatusOK, out.Bytes())
}
