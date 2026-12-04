// Package funcmap holds the functions a template calls: an icon's drawing, a route's address and a static
// file's address. Each fails on a name that does not exist, so a template that names one fails its page's test
// and never prints an empty address.
package funcmap

import (
	"errors"
	"fmt"
	"html/template"
)

// Icons is the icon pack the templates print from.
type Icons interface {
	Icon(name, size string) (template.HTML, error)
}

// Static is the files a page loads.
type Static interface {
	Path(name string) (string, error)
}

// Routes turns a route's name into its address. The route table is built after the templates are parsed, so
// the templates hold this and the router fills it in.
type Routes struct {
	reverse func(name string, params ...any) string
}

// Use sets the function that knows the routes. The router calls it once, before any page is rendered.
func (r *Routes) Use(reverse func(name string, params ...any) string) {
	r.reverse = reverse
}

// Path returns the address of the route of that name, with the parameters put in its path in their order.
func (r *Routes) Path(name string, params ...any) (string, error) {
	if r.reverse == nil {
		return "", errors.New("the routes are not built yet")
	}
	address := r.reverse(name, params...)
	if address == "" {
		return "", fmt.Errorf("no route named %q", name)
	}
	return address, nil
}

// New returns the functions under the names a template calls them by: `icon "plus"` or `icon "plus" "sm"`,
// `route "home"`, `static "css/app.css"`, and `dict "Title" "Button" "Samples" .Buttons`, which hands a
// template several named values at once.
func New(icons Icons, static Static, routes *Routes) template.FuncMap {
	return template.FuncMap{
		"icon":   IconFunc(icons),
		"route":  routes.Path,
		"static": static.Path,
		"dict":   dict,
	}
}

// IconFunc returns the function a template calls as `icon "plus"` or `icon "plus" "sm"`, drawing from the
// icons given: the renderer gives each icon pack in use a function of its own.
func IconFunc(icons Icons) func(name string, size ...string) (template.HTML, error) {
	return func(name string, size ...string) (template.HTML, error) {
		switch len(size) {
		case 0:
			return icons.Icon(name, "")
		case 1:
			return icons.Icon(name, size[0])
		default:
			return "", fmt.Errorf("the icon %q is given %d sizes", name, len(size))
		}
	}
}

// dict returns the values under their names, given in turn: a name, its value, the next name.
func dict(pairs ...any) (map[string]any, error) {
	if len(pairs)%2 != 0 {
		return nil, errors.New("dict is given a name with no value")
	}
	values := make(map[string]any, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		name, ok := pairs[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict is given %v where a name stands", pairs[i])
		}
		values[name] = pairs[i+1]
	}
	return values, nil
}
