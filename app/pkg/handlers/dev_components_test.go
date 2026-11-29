package handlers

import (
	"net/http"
	"net/url"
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

	// The sheet shows a page's heading once a mode, beside the page's own: three titles on this one page, where
	// a page of the app has one.
	assert.Equal(t, 1, document.Find("main > h1").Length())
	assert.Equal(t, 3, document.Find("h1").Length())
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
		{"a button of each kind and state, with a dialog's and a block's", "button.lw-button", 21},
		{"the neutral buttons", `button.lw-button[data-variant="neutral"]`, 14},
		{"the accent buttons, a dialog's action and an empty block's with them", `button.lw-button[data-variant="accent"]`, 4},
		{"the danger buttons", `button.lw-button[data-variant="danger"]`, 3},
		{"the busy buttons", `.lw-button[aria-busy="true"]`, 2},
		{"the disabled button", ".lw-button[disabled]", 1},
		{"the icon alone, with its name and its tooltip", `.lw-button[data-size="square"][aria-label="Search"][title="Search"]`, 1},
		{"the buttons that act on their own", `button.lw-button[type="button"]`, 18},
		{"the links, with a message's, a trail's, a panel's, a fold's and a pagination's", "a.lw-link[href]", 17},
		{"the current link", `.lw-link[aria-current="page"]`, 1},
		{"the links in a sentence", `.lw-link[data-variant="inline"]`, 4},
		{"the link that leaves", `.lw-link[target="_blank"][rel="noopener noreferrer"]`, 1},
		{"every component that stands in the field's frame", ".lw-field", 15},
		{"the inputs", `.lw-field input[data-part="control"]`, 9},
		{"the text areas", `.lw-textarea textarea[data-part="control"]`, 2},
		{"the selects", `.lw-select select[data-part="control"]`, 2},
		{"the choice a select was given", `.lw-select option[selected]`, 2},
		{"the fields in error, each naming its error", `.lw-field [data-part="control"][aria-invalid="true"][aria-describedby$="-error"]`, 4},
		{"an error with its icon and its words", `.lw-field [data-part="error"] svg.lw-icon + span`, 4},
		{"the optional fields, marked", `.lw-field [data-part="optional"]`, 4},
		{"the required fields, said to a screen reader", `.lw-field [data-part="control"][aria-required="true"]`, 11},
		{"the disabled controls of a field", `.lw-field [data-part="control"][disabled]`, 2},
		{"a field's help, named by its control", `.lw-field [data-part="control"][aria-describedby$="-help"]`, 3},
		{"the short and the medium fields", ".lw-field[data-size]", 7},
		{"the comboboxes, each a select until the script comes", `.lw-combobox[data-combobox] select[data-part="control"]`, 2},
		{"a combobox's search, hidden until then", `.lw-combobox input[data-part="search"][role="combobox"][hidden]`, 2},
		{"a combobox's list, named by its search", `.lw-combobox ul[role="listbox"][hidden]`, 2},
		{"the choice a combobox was given", ".lw-combobox option[selected]", 1},
		{"the empty choice of an optional combobox", `.lw-combobox option[value=""]`, 1},
		{"the autocomplete, fed by htmx", `.lw-autocomplete[data-autocomplete] input[role="combobox"][hx-get][hx-target]`, 1},
		{"the file uploads", `.lw-fileupload input[type="file"][accept=".zip"]`, 2},
		{"the checkboxes", `.lw-checkbox input[type="checkbox"]`, 4},
		{"the ticked boxes", ".lw-checkbox input[checked]", 2},
		{"the box in error", `.lw-checkbox input[aria-invalid="true"][aria-errormessage]`, 1},
		{"the dropdowns, each open with no script", "details.lw-dropdown[data-dropdown] > summary.lw-button[aria-haspopup=\"menu\"]", 7},
		{"the menu in each dropdown's panel", `.lw-dropdown > [data-part="panel"] > ul.lw-menu[data-menu][role="menu"]`, 7},
		{"a menu's entries", `.lw-menu[role="menu"] [role="menuitem"]`, 19},
		{"the entries that lead somewhere", `.lw-menu a[data-part="item"][href]`, 13},
		{"the entries that act, each sent with the token", `.lw-menu form[method="post"] input[name="_csrf"] + button[role="menuitem"]`, 6},
		{"the entry that deletes", `.lw-menu [data-part="item"][data-variant="danger"]`, 5},
		{"the choice in force, with its check", `.lw-menu [aria-current="true"] [data-part="check"]`, 1},
		{"the rule between two groups", `.lw-menu [role="separator"]`, 5},
		{"the dropdown hung from its end, opened by an icon with a name", `.lw-dropdown[data-align="end"] > summary[data-size="square"][aria-label]`, 5},
		{"the dialogs, each named by its title", "dialog.lw-dialog[data-dialog][aria-labelledby][aria-describedby]", 2},
		{"the confirm", `dialog.lw-confirm[role="alertdialog"]`, 1},
		{"the buttons that open a dialog", `button[data-dialog-open][aria-haspopup="dialog"]`, 2},
		{"the confirmed action, sent with the token by the danger button", `.lw-confirm form[method="post"] input[name="_csrf"] + button[data-variant="danger"]`, 1},
		{"the task of a dialog, with its one action", `dialog.lw-dialog:not(.lw-confirm) form.lw-form[method="post"] button[type="submit"][data-variant="accent"]`, 1},
		{"the way out of a dialog, which sends nothing", `.lw-dialog .lw-form button[type="button"][data-dialog-close]`, 1},
		{"the way out of a confirm, where the focus opens", `.lw-confirm form[method="dialog"] button[type="submit"][autofocus]`, 1},
		{"the messages, each with its icon", `.lw-message > [data-part="icon"] svg.lw-icon`, 4},
		{"the messages that wait their turn", `.lw-message[role="status"]`, 3},
		{"the message that interrupts", `.lw-message[data-variant="danger"][role="alert"]`, 1},
		{"the heading: a page's one title, under its trail", `header.lw-heading > nav.lw-trail + [data-part="row"] > h1[data-part="title"]`, 1},
		{"the heading's icon, in the object's colour", `.lw-heading h1 > [data-part="icon"][data-color="red"] svg.lw-icon`, 1},
		{"the heading's count and its two actions", `.lw-heading [data-part="count"] + [data-part="actions"] > *`, 2},
		{"the trails", `nav.lw-trail[aria-label="Breadcrumb"] > ol`, 2},
		{"a trail's places above the page, each a link", ".lw-trail li > a.lw-link[href]", 3},
		{"a trail's open page, as words", `.lw-trail li:last-child > [data-part="current"][aria-current="page"]`, 2},
		{"a trail's marks between two places", `.lw-trail [data-part="separator"] svg.lw-icon`, 3},
		{"the sets of tabs, each named", "nav.lw-tabs[aria-label] > ul", 2},
		{"the tabs, each a link to its view", `.lw-tabs a[data-part="tab"][href]`, 8},
		{"the open view of each set", `.lw-tabs a[data-part="tab"][aria-current="page"]`, 2},
		{"the views that say how many they hold", `.lw-tabs [data-part="label"] + [data-part="count"]`, 4},
		{"the section, named by its title", `section.lw-section[aria-labelledby] > h2[data-part="title"] + [data-part="text"] + [data-part="body"]`, 1},
		{"the panels, each under its head", `section.lw-panel[aria-labelledby] > header[data-part="head"] + [data-part="body"]`, 2},
		{"the panel's count and its way to the whole", `.lw-panel [data-part="count"] + [data-part="more"] a.lw-link[data-variant="inline"]`, 1},
		{"the cards", `section.lw-card[aria-labelledby] > header[data-part="head"] + [data-part="body"]`, 2},
		{"the card's sentence on what it holds", `.lw-card > [data-part="head"] > h2 + [data-part="text"]`, 1},
		{"the lists of facts", "dl.lw-keyvalue", 3},
		{"a fact's row: its name, then its value", `.lw-keyvalue [data-part="row"] > dt[data-part="key"] ~ dd[data-part="value"]`, 8},
		{"a row's note, under its name", `.lw-keyvalue dt + dd[data-part="note"]`, 2},
		{"the values in the monospace face", `.lw-keyvalue [data-part="value"][data-variant="mono"]`, 3},
		{"the rows that hold a control", `.lw-keyvalue [data-part="value"] > .lw-button, .lw-keyvalue [data-part="value"] > .lw-badge`, 3},
		{"the folds, each opened by its title", "details.lw-fold > summary + [data-part=\"body\"]", 2},
		{"the fold printed open, with its count", `details.lw-fold[open] > summary [data-part="count"]`, 1},
		{"the badges, each with its words", `.lw-badge[data-variant] > [data-part="label"]`, 9},
		{"the badges of a state, each with an icon beside its colour", `.lw-badge:not([data-variant="neutral"]) > svg.lw-icon`, 8},
		{"the tables, each in a box a keyboard reaches", `.lw-table[role="region"][aria-label][tabindex="0"] > table > caption`, 2},
		{"a table's headers", `.lw-table thead th[scope="col"]`, 12},
		{"the sorted column, which says its direction", `.lw-table th[aria-sort="ascending"] > a[data-part="sort"] svg[data-icon="arrowup"]`, 2},
		{"the column that can be sorted and is not", `.lw-table th:not([aria-sort]) > a[data-part="sort"] svg[data-icon="arrowupdown"]`, 2},
		{"the column of numbers, set to the end with its header", `.lw-table th[data-align="end"], .lw-table td[data-align="end"]`, 5},
		{"the header of a row's actions, said and not shown", `.lw-table th[data-part="actions"] > [data-part="hidden"]`, 2},
		{"a row's name, in its first cell", `.lw-table tbody th[scope="row"][data-variant="mono"]`, 3},
		{"a row's actions", `.lw-table td[data-part="actions"] details.lw-dropdown[data-align="end"]`, 3},
		{"the table with no row, which says so across its columns", `.lw-table tr[data-part="empty"] > td[colspan="6"] > .lw-emptystate`, 1},
		{"the paginations", `nav.lw-pagination[aria-label="Pages"] > [data-part="summary"]`, 2},
		{"the ways to the page before and the page after", `.lw-pagination [data-part="steps"] a.lw-link[rel]`, 3},
		{"what a block says when empty", `.lw-emptystate[data-variant="empty"]:not([role]) > [data-part="icon"] + [data-part="title"]`, 3},
		{"what a block says when it failed, at once", `.lw-emptystate[data-variant="failed"][role="alert"] [data-part="action"] > .lw-button`, 1},
		{"the skeletons, each named", `.lw-loading[role="status"][aria-busy="true"][aria-label]`, 2},
		{"a skeleton's rows", `.lw-loading > [data-part="row"]`, 7},
		{"the switches", `.lw-switch input[type="checkbox"][role="switch"]`, 4},
		{"the switches that are on", ".lw-switch input[checked]", 2},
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
		sheet.Find("dialog").Each(func(_ int, dialog *goquery.Selection) {
			for _, name := range []string{"aria-labelledby", "aria-describedby"} {
				assert.True(t, ids[dialog.AttrOr(name, "")], "%s: a dialog names %s, which is not on the page", mode, dialog.AttrOr(name, ""))
			}
			opener := sheet.Find(`[data-dialog-open="` + dialog.AttrOr("id", "") + `"]`)
			assert.Equal(t, 1, opener.Length(), "%s: no button opens the dialog %s", mode, dialog.AttrOr("id", ""))
		})
		// Every control has a label tied to it, and every note a control names is on the page.
		sheet.Find(`input:not([data-part="search"]):not([type="hidden"]), textarea, select`).Each(func(_ int, control *goquery.Selection) {
			id := control.AttrOr("id", "")
			assert.Equal(t, 1, sheet.Find(`label[for="`+id+`"]`).Length(), "%s: the control %s has no label", mode, id)
			for note := range strings.FieldsSeq(control.AttrOr("aria-describedby", "") + " " + control.AttrOr("aria-errormessage", "")) {
				assert.True(t, ids[note], "%s: the control %s names the note %s, which is not on the page", mode, id, note)
			}
		})
	})
}

// TestDev_SampleFormSaysWhatIsWrongBesideEachField opens a database in a temporary folder.
func TestDev_SampleFormSaysWhatIsWrongBesideEachField(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionDesktop)
	c.Development = true
	router, err := NewRouter(c)
	require.NoError(t, err)
	post := func(values url.Values) *tests.Response {
		return tests.NewRequest(t, router, "/dev/components").Host(tests.DesktopHost).Header("Sec-Fetch-Site", "same-origin").Post(values).Do()
	}

	// At rest: one part for each control, the token every form sends back, and an action that is never disabled.
	form := tests.NewRequest(t, router, "/dev/components").Host(tests.DesktopHost).Do().Document().Find("[data-form-sample] form.lw-form")
	require.Equal(t, 1, form.Length())
	assert.Equal(t, "post", form.AttrOr("method", ""))
	assert.Equal(t, "multipart/form-data", form.AttrOr("enctype", ""), "a form with a file is not sent in parts")
	assert.NotEmpty(t, form.Find(`input[type="hidden"][name="_csrf"]`).AttrOr("value", ""))
	assert.Equal(t, 9, form.Find(".lw-field, .lw-checkbox, .lw-switch").Length())
	assert.Equal(t, 1, form.Find(`button.lw-button[type="submit"][data-variant="accent"]:not([disabled])`).Length())
	assert.Equal(t, 0, form.Find(`[data-part="summary"], [aria-invalid]`).Length(), "a form at rest shows an error")

	// Sent with one answer wrong and two missing: what was typed is kept, each error stands beside its field
	// and in the list at the top, and the first field in error takes the focus.
	response := post(url.Values{"address": {"linkwy"}, "title": {"Linkwy"}})
	require.Equal(t, http.StatusUnprocessableEntity, response.Code)
	form = response.Document().Find("[data-form-sample] form.lw-form")
	assert.Equal(t, "linkwy", form.Find("#field-address").AttrOr("value", ""))
	assert.Equal(t, "Linkwy", form.Find("#field-title").AttrOr("value", ""))
	assert.Equal(t, "Enter a web address, as https://example.com.", form.Find("#field-address-error span").Text())
	assert.Equal(t, "Display is needed.", form.Find("#field-display-error span").Text())
	assert.Equal(t, "Catalog is needed.", form.Find("#field-catalog-error span").Text())
	assert.Equal(t, 3, form.Find(`[data-part="control"][aria-invalid="true"]`).Length())
	assert.Equal(t, 1, form.Find("[autofocus]").Length())
	assert.Equal(t, "field-address", form.Find("[autofocus]").AttrOr("id", ""))
	summary := form.Find(`[data-part="summary"][role="alert"] a`)
	require.Equal(t, 3, summary.Length())
	summary.Each(func(_ int, link *goquery.Selection) {
		assert.Equal(t, 1, form.Find(link.AttrOr("href", "")).Length(), "the list names %s, which is no field", link.AttrOr("href", ""))
	})

	// Sent whole: nothing is wrong, and the page says so.
	response = post(url.Values{"address": {"https://linkwy.com"}, "display": {"cards"}, "catalog": {"reading"}, "pinned": {"true"}})
	require.Equal(t, http.StatusOK, response.Code)
	document := response.Document()
	assert.Equal(t, 1, document.Find(`[data-form-sample] > [role="status"]`).Length())
	assert.Equal(t, 0, document.Find("form.lw-form [aria-invalid]").Length())
	assert.Equal(t, 1, document.Find("form.lw-form #field-pinned[checked]").Length(), "a ticked box came back empty")
	assert.Equal(t, "cards", document.Find("form.lw-form #field-display option[selected]").AttrOr("value", ""))

	// The autocomplete's source answers with the options alone.
	suggestions := tests.NewRequest(t, router, "/dev/components/suggest?tag=re").Host(tests.DesktopHost).Do()
	require.Equal(t, http.StatusOK, suggestions.Code)
	assert.Equal(t, `<li role="option" data-value="recipe">recipe</li><li role="option" data-value="reference">reference</li>`, suggestions.Body.String())
}

// TestDev_ToastIsSentAsAnEvent opens a database in a temporary folder.
func TestDev_ToastIsSentAsAnEvent(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionDesktop)
	c.Development = true
	router, err := NewRouter(c)
	require.NoError(t, err)

	// The page has the one region toasts are shown in, whose pattern sends its action with the token, and two
	// buttons that ask for a toast.
	document := tests.NewRequest(t, router, "/dev/components").Host(tests.DesktopHost).Do().Document()
	assert.Equal(t, 1, document.Find(`.lw-toasts[data-toasts][aria-live="polite"] template[data-toast-template]`).Length())
	assert.Equal(t, 0, document.Find("[data-toasts] > [data-toast]").Length(), "a page that reports nothing shows a toast")
	assert.Equal(t, 2, document.Find(`[data-toast-sample] button[hx-post][hx-swap="none"]`).Length())
	pattern, err := document.Find("template[data-toast-template]").Html()
	require.NoError(t, err)
	assert.Regexp(t, `<form data-part="action" method="post" action="" hidden="?"?>\s*<input type="hidden" name="_csrf" value="[^"]+"`, pattern)
	assert.NotContains(t, pattern, `data-for="danger"`, "a toast has a kind for a failure")

	cases := []struct {
		name string
		path string
		want string
	}{
		{name: "a result", path: "/dev/components/toast", want: `{"toast":{"variant":"success","text":"The link was saved."}}`},
		{name: "an action that ran, with the way to undo it", path: "/dev/components/toast?kind=undo", want: `{"toast":{"variant":"info","text":"3 links moved to the trash.","actionLabel":"Undo","actionUrl":"/dev/components/toast"}}`},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			response := tests.NewRequest(t, router, tt.path).Host(tests.DesktopHost).Header("Sec-Fetch-Site", "same-origin").Header("HX-Request", "true").Post(url.Values{}).Do()
			require.Equal(t, http.StatusNoContent, response.Code)
			assert.JSONEq(t, tt.want, response.Header().Get("HX-Trigger"))
			assert.Zero(t, response.Body.Len())
		})
	}

	// A form sent with no script reads no event: it is led back to the sheet.
	plain := tests.NewRequest(t, router, "/dev/components/toast").Host(tests.DesktopHost).Header("Sec-Fetch-Site", "same-origin").Post(url.Values{}).Do()
	assert.Equal(t, http.StatusSeeOther, plain.Code)
	assert.Equal(t, "/dev/components", plain.Header().Get("Location"))
	assert.Empty(t, plain.Header().Get("HX-Trigger"))
}
