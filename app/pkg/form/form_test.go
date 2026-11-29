package form

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// linkForm is a form as a handler declares one.
type linkForm struct {
	Address string `form:"address" label:"Address" validate:"required,http_url,max=2000"`
	Title   string `form:"title" label:"Title" validate:"max=10"`
	Email   string `form:"email" label:"Email" validate:"omitempty,email"`
	Display string `form:"display" label:"Display" validate:"required,oneof=headlines list cards"`
	Pinned  bool   `form:"pinned" label:"Pin it"`
}

// submit sends the values as a form and returns what Submit made of them.
func submit(t *testing.T, values url.Values) (*Submission, linkForm) {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(values.Encode()))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationForm)
	var dest linkForm
	submission, err := Submit(echo.New().NewContext(request, httptest.NewRecorder()), &dest)
	require.NoError(t, err)
	return submission, dest
}

func TestSubmit_ReadsAndTrimsWhatWasTyped(t *testing.T) {
	submission, dest := submit(t, url.Values{"address": {"  https://linkwy.com  "}, "display": {"list"}, "pinned": {"true"}})
	assert.True(t, submission.Valid(), submission.Errors())
	assert.Equal(t, linkForm{Address: "https://linkwy.com", Display: "list", Pinned: true}, dest)
}

func TestSubmit_SaysWhatIsWrongBesideEachField(t *testing.T) {
	tests := []struct {
		name   string
		values url.Values
		want   map[string]string
	}{
		{name: "nothing filled", values: url.Values{}, want: map[string]string{"address": "Address is needed.", "display": "Display is needed."}},
		{name: "spaces alone", values: url.Values{"address": {"   "}, "display": {"list"}}, want: map[string]string{"address": "Address is needed."}},
		{name: "no web address", values: url.Values{"address": {"linkwy"}, "display": {"list"}}, want: map[string]string{"address": "Enter a web address, as https://example.com."}},
		{name: "too long", values: url.Values{"address": {"https://a.com"}, "display": {"list"}, "title": {"eleven chars"}}, want: map[string]string{"title": "Title can be 10 characters at most."}},
		{name: "no email address", values: url.Values{"address": {"https://a.com"}, "display": {"list"}, "email": {"me"}}, want: map[string]string{"email": "Enter an email address, as name@example.com."}},
		{name: "a choice that is none", values: url.Values{"address": {"https://a.com"}, "display": {"grid"}}, want: map[string]string{"display": "Choose one of the choices of Display."}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			submission, _ := submit(t, tt.values)
			assert.False(t, submission.Valid())
			assert.Equal(t, tt.want, submission.Errors())
		})
	}
}

func TestSubmission_SetError_MarksAFieldTheHandlerRefused(t *testing.T) {
	submission, _ := submit(t, url.Values{"address": {"https://linkwy.com"}, "display": {"list"}})
	submission.SetError("address", "This address is already saved.")
	assert.False(t, submission.Valid())
	assert.Equal(t, "This address is already saved.", submission.Errors()["address"])
}
