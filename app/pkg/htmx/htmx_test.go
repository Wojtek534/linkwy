package htmx

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrigger_NamesTheEventAndItsDetail(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx := echo.New().NewContext(httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", http.NoBody), recorder)

	require.NoError(t, Trigger(ctx, "toast", map[string]string{"text": "Moved <b>3</b> links"}))
	// The detail is JSON in a header: markup in it is escaped, so it can never be read as markup.
	assert.JSONEq(t, `{"toast":{"text":"Moved <b>3</b> links"}}`, recorder.Header().Get("HX-Trigger"))
	assert.NotContains(t, recorder.Header().Get("HX-Trigger"), "<b>")

	require.ErrorContains(t, Trigger(ctx, "toast", func() {}), "writing the event toast")
}

func TestIsRequest(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   bool
	}{
		{name: "a request htmx sent", header: "true", want: true},
		{name: "a form's or a link's request", header: "", want: false},
		{name: "a header with another word", header: "1", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", http.NoBody)
			if tt.header != "" {
				request.Header.Set("HX-Request", tt.header)
			}
			assert.Equal(t, tt.want, IsRequest(echo.New().NewContext(request, httptest.NewRecorder())))
		})
	}
}
