package handlers

import (
	"net/http"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// TestDev_ComponentsPrintsEveryComponentInEveryState opens a database in a temporary folder.
func TestDev_ComponentsPrintsEveryComponentInEveryState(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionDesktop)
	c.Development = true
	router, err := NewRouter(c)
	require.NoError(t, err)
	response := tests.NewRequest(t, router, "/dev/components").Host(tests.DesktopHost).Do()
	require.Equal(t, http.StatusOK, response.Code)
	document := response.Document()

	assert.Equal(t, 1, document.Find("h1").Length())
	assert.Equal(t, 0, document.Find("[style], style").Length(), "a component carries a style of its own")
	ids := map[string]bool{}
	document.Find("[id]").Each(func(_ int, element *goquery.Selection) {
		id := element.AttrOr("id", "")
		assert.False(t, ids[id], "two elements share the id %s", id)
		ids[id] = true
	})

	// What each mode's sheet must show: a selector, and how many times it stands there.
	want := []struct {
		name     string
		selector string
		count    int
	}{
		{"a button of each kind and state", "button.lw-button", 9},
		{"the neutral buttons", `.lw-button[data-variant="neutral"]`, 6},
		{"the accent buttons", `.lw-button[data-variant="accent"]`, 2},
		{"the danger button", `.lw-button[data-variant="danger"]`, 1},
		{"the busy buttons", `.lw-button[aria-busy="true"]`, 2},
		{"the disabled button", ".lw-button[disabled]", 1},
		{"the icon alone, with its name and its tooltip", `.lw-button[data-size="square"][aria-label="Search"][title="Search"]`, 1},
		{"a button's type", `.lw-button[type="button"]`, 9},
		{"the links", "a.lw-link[href]", 5},
		{"the current link", `.lw-link[aria-current="page"]`, 1},
		{"the link in a sentence", `.lw-link[data-variant="inline"]`, 1},
		{"the link that leaves", `.lw-link[target="_blank"][rel="noopener noreferrer"]`, 1},
		{"the fields, the text areas and the selects", ".lw-field", 9},
		{"the inputs", `.lw-field input[data-part="control"]`, 5},
		{"the text areas", `.lw-textarea textarea[data-part="control"]`, 2},
		{"the selects", `.lw-select select[data-part="control"]`, 2},
		{"the choice a select was given", `.lw-select option[selected]`, 2},
		{"the fields in error, each naming its error", `.lw-field [data-part="control"][aria-invalid="true"][aria-describedby$="-error"]`, 2},
		{"an error with its icon and its words", `.lw-field [data-part="error"] svg.lw-icon + span`, 2},
		{"the optional fields, marked", `.lw-field [data-part="optional"]`, 2},
		{"the required fields, said to a screen reader", `.lw-field [data-part="control"][aria-required="true"]`, 7},
		{"the disabled controls of a field", `.lw-field [data-part="control"][disabled]`, 2},
		{"a field's help, named by its control", `.lw-field [data-part="control"][aria-describedby$="-help"]`, 1},
		{"the short and the medium fields", ".lw-field[data-size]", 4},
		{"the checkboxes", `.lw-checkbox input[type="checkbox"]`, 4},
		{"the ticked boxes", ".lw-checkbox input[checked]", 2},
		{"the box in error", `.lw-checkbox input[aria-invalid="true"][aria-errormessage]`, 1},
		{"the switches", `.lw-switch input[type="checkbox"][role="switch"]`, 3},
		{"the switch that is on", ".lw-switch input[checked]", 1},
		{"the disabled switch", ".lw-switch input[disabled]", 1},
	}
	sheets := document.Find("[data-sheet]")
	require.Equal(t, 2, sheets.Length(), "the page shows one sheet a mode")
	sheets.Each(func(_ int, sheet *goquery.Selection) {
		mode := sheet.AttrOr("data-sheet", "")
		assert.True(t, sheet.HasClass(mode), "the sheet of %s does not set its mode", mode)
		for _, tt := range want {
			assert.Equal(t, tt.count, sheet.Find(tt.selector).Length(), "%s: %s", mode, tt.name)
		}
		// Every control has a label tied to it, and every note a control names is on the page.
		sheet.Find("input, textarea, select").Each(func(_ int, control *goquery.Selection) {
			id := control.AttrOr("id", "")
			assert.Equal(t, 1, sheet.Find(`label[for="`+id+`"]`).Length(), "%s: the control %s has no label", mode, id)
			for note := range strings.FieldsSeq(control.AttrOr("aria-describedby", "") + " " + control.AttrOr("aria-errormessage", "")) {
				assert.True(t, ids[note], "%s: the control %s names the note %s, which is not on the page", mode, id, note)
			}
		})
	})
}
