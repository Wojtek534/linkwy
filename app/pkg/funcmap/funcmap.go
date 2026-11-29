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
// `route "home"`, `static "css/app.css"`.
func New(icons Icons, static Static, routes *Routes) template.FuncMap {
	return template.FuncMap{
		"icon": func(name string, size ...string) (template.HTML, error) {
			switch len(size) {
			case 0:
				return icons.Icon(name, "")
			case 1:
				return icons.Icon(name, size[0])
			default:
				return "", fmt.Errorf("the icon %q is given %d sizes", name, len(size))
			}
		},
		"route":  routes.Path,
		"static": static.Path,
	}
}
