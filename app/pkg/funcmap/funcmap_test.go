package funcmap

import (
	"bytes"
	"errors"
	"html/template"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeIcons and fakeStatic stand for the pack and the files: each knows one name.
type (
	fakeIcons  struct{}
	fakeStatic struct{}
)

func (fakeIcons) Icon(name, size string) (template.HTML, error) {
	if name != "plus" {
		return "", errors.New("no icon named " + name)
	}
	return template.HTML(`<svg data-size="` + size + `"/>`), nil // #nosec G203 -- a fixed drawing of this test
}

func (fakeStatic) Path(name string) (string, error) {
	if name != "css/app.css" {
		return "", errors.New("no static file named " + name)
	}
	return "/static/abc/" + name, nil
}

// routes knows the route "item", whose address takes one parameter.
func routes() *Routes {
	r := new(Routes)
	r.Use(func(name string, params ...any) string {
		if name != "item" || len(params) != 1 {
			return ""
		}
		id, _ := params[0].(string)
		return "/items/" + id
	})
	return r
}

func TestNew_PrintsWhatATemplateAsksFor(t *testing.T) {
	tests := []struct {
		name     string
		template string
		want     string
		wantErr  string
	}{
		{name: "an icon", template: `{{ icon "plus" }}`, want: `<svg data-size=""/>`},
		{name: "an icon with its size", template: `{{ icon "plus" "sm" }}`, want: `<svg data-size="sm"/>`},
		{name: "an icon with two sizes", template: `{{ icon "plus" "sm" "lg" }}`, wantErr: "given 2 sizes"},
		{name: "an icon the pack lacks", template: `{{ icon "minus" }}`, wantErr: "no icon named minus"},
		{name: "a route", template: `<a href="{{ route "item" "7" }}">`, want: `<a href="/items/7">`},
		{name: "a route nobody declared", template: `{{ route "nowhere" }}`, wantErr: `no route named "nowhere"`},
		{name: "a static file", template: `<link href="{{ static "css/app.css" }}">`, want: `<link href="/static/abc/css/app.css">`},
		{name: "a static file nobody built", template: `{{ static "css/none.css" }}`, wantErr: "no static file named css/none.css"},
		{name: "several named values", template: `{{ with dict "Title" "Button" "Count" 2 }}{{ .Title }} {{ .Count }}{{ end }}`, want: "Button 2"},
		{name: "a name with no value", template: `{{ dict "Title" }}`, wantErr: "a name with no value"},
		{name: "a value where a name stands", template: `{{ dict 1 "Button" }}`, wantErr: "where a name stands"},
	}
	funcs := New(fakeIcons{}, fakeStatic{}, routes())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := template.New("t").Funcs(funcs).Parse(tt.template)
			require.NoError(t, err)
			var out bytes.Buffer
			err = parsed.Execute(&out, nil)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, out.String())
		})
	}
}

func TestRoutes_FailBeforeTheRouterIsBuilt(t *testing.T) {
	_, err := new(Routes).Path("home")
	require.ErrorContains(t, err, "not built yet")
}
