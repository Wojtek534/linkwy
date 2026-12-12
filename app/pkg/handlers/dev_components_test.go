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

	// The sheet shows the title of a page in its heading, a note read, two notes edited and three first runs,
	// once a mode, beside the page's own: twenty-one titles on this one page, where a page of the app has one.
	assert.Equal(t, 1, document.Find("main > h1").Length())
	assert.Equal(t, 21, document.Find("h1").Length())
	assert.Equal(t, 0, document.Find("[style], style").Length(), "a component carries a style of its own")
	ids := map[string]bool{}
	document.Find("[id]").Each(func(_ int, element *goquery.Selection) {
		id := element.AttrOr("id", "")
		assert.False(t, ids[id], "two elements share the id %s", id)
		ids[id] = true
	})

	sheets := document.Find("[data-sheet]")
	require.Equal(t, 2, sheets.Length(), "the page shows one sheet a mode")
	sheets.Each(func(_ int, sheet *goquery.Selection) {
		mode := sheet.AttrOr("data-sheet", "")
		assert.True(t, sheet.HasClass(mode), "the sheet of %s does not set its mode", mode)
		// The lists' and the shell's samples hold every kind of component again, in their rows and panes: the counts above are
		// of the samples outside them, and the lists' own are counted on their own below.
		for _, tt := range devSheetWants {
			assert.Equal(t, tt.count, outsideLists(sheet.Find(tt.selector)).Length(), "%s: %s", mode, tt.name)
		}
		lists := sheet.Find(`[data-group="lists"]`)
		require.Equal(t, 1, lists.Length())
		for _, tt := range devListWants {
			assert.Equal(t, tt.count, lists.Find(tt.selector).Length(), "%s: %s", mode, tt.name)
		}
		shell := sheet.Find(`[data-group="shell"]`)
		require.Equal(t, 1, shell.Length())
		for _, tt := range devShellWants {
			assert.Equal(t, tt.count, shell.Find(tt.selector).Length(), "%s: %s", mode, tt.name)
		}
		// Every drag order names the form its new order is sent with, and the form stands on the page.
		lists.Find("[data-sortable]").Each(func(_ int, order *goquery.Selection) {
			form := sheet.Find("#" + order.AttrOr("data-sortable", ""))
			assert.True(t, form.Is("form[data-sortable-form]"), "%s: the drag order names %s, which is not its form", mode, order.AttrOr("data-sortable", ""))
		})
		sheet.Find("dialog[data-dialog]").Each(func(_ int, dialog *goquery.Selection) {
			for _, name := range []string{"aria-labelledby", "aria-describedby"} {
				assert.True(t, ids[dialog.AttrOr(name, "")], "%s: a dialog names %s, which is not on the page", mode, dialog.AttrOr(name, ""))
			}
			opener := sheet.Find(`[data-dialog-open="` + dialog.AttrOr("id", "") + `"]`)
			assert.Equal(t, 1, opener.Length(), "%s: no button opens the dialog %s", mode, dialog.AttrOr("id", ""))
		})
		// Every control has a label tied to it, and every note a control names is on the page.
		// A row's box and the box that ticks every row are named by their words alone: the row is their label.
		sheet.Find(`[data-part="select"] input`).Each(func(_ int, box *goquery.Selection) {
			assert.NotEmpty(t, box.AttrOr("aria-label", ""), "%s: a row's box has no name", mode)
		})
		// A group's box in the first run is named by its words; a task's box in a note's text is shown, not used.
		sheet.Find(`input:not([data-part="search"]):not([type="hidden"]), textarea, select`).Not(`[data-part="select"] input, [data-part="group-box"] input, .lw-markdown input`).Each(func(_ int, control *goquery.Selection) {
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
		{name: "a new order", path: "/dev/components/toast?kind=order", want: `{"toast":{"variant":"success","text":"The new order is saved."}}`},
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

// outsideLists keeps the elements that stand outside the lists' and the shell's samples.
func outsideLists(found *goquery.Selection) *goquery.Selection {
	return found.FilterFunction(func(_ int, element *goquery.Selection) bool {
		return element.Closest("[data-group]").Length() == 0
	})
}

// TestDev_PaneIsSentForASampleItem opens a database in a temporary folder.
func TestDev_PaneIsSentForASampleItem(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionDesktop)
	c.Development = true
	router, err := NewRouter(c)
	require.NoError(t, err)

	// A row asks for its item's pane, which comes as a part: no page around it.
	response := tests.NewRequest(t, router, "/dev/components/pane?id=3&mode=dark").Host(tests.DesktopHost).Do()
	require.Equal(t, http.StatusOK, response.Code)
	assert.NotContains(t, response.Body.String(), "<html")
	pane := response.Document().Find("aside.lw-pane")
	require.Equal(t, 1, pane.Length())
	assert.Equal(t, "pane-dark", pane.AttrOr("id", ""))
	assert.Equal(t, "Questions for the accountant", pane.Find("h2").Text())
	assert.Equal(t, "Note", pane.Find(`[data-part="type"]`).Text())
	assert.Equal(t, 0, pane.Find(`a[data-part="site"]`).Length(), "a note's pane leads to a site")
	assert.Contains(t, pane.Find(`[data-menu] button[data-variant="danger"]`).Text(), "Delete note")
	assert.NotEmpty(t, pane.Find(`input[name="_csrf"]`).First().AttrOr("value", ""))

	for _, path := range []string{"/dev/components/pane?id=9&mode=dark", "/dev/components/pane?id=3&mode=sepia", "/dev/components/pane"} {
		assert.Equal(t, http.StatusNotFound, tests.NewRequest(t, router, path).Host(tests.DesktopHost).Do().Code, path)
	}
}

// devWant is what a mode's sheet must show: a selector, and how many times it stands there.
type devWant struct {
	name     string
	selector string
	count    int
}

// devSheetWants are counted on each sheet, outside the lists' samples.
var devSheetWants = []devWant{
	{"a button of each kind and state, with a dialog's and a block's", "button.lw-button", 26},
	{"the neutral buttons", `button.lw-button[data-variant="neutral"]`, 16},
	{"the accent buttons, a dialog's action and an empty block's with them", `button.lw-button[data-variant="accent"]`, 5},
	{"the ghost buttons, one a toggle that is on", `button.lw-button[data-variant="ghost"]`, 2},
	{"the toggle, pressed", `button.lw-button[data-variant="ghost"][aria-pressed="true"]`, 1},
	{"the small and the large button", `button.lw-button[data-size="small"], button.lw-button[data-size="large"]`, 2},
	{"the danger buttons", `button.lw-button[data-variant="danger"]`, 3},
	{"the busy buttons", `.lw-button[aria-busy="true"]`, 2},
	{"the disabled button", ".lw-button[disabled]", 1},
	{"the icon alone, with its name and its tooltip", `.lw-button[data-size="square"][aria-label="Search"][title="Search"]`, 1},
	{"the buttons that act on their own", `button.lw-button[type="button"]`, 23},
	{"the button hooked to its script, hidden until the script shows it, with the words it says", `button.lw-button[data-hook="open-all"][hidden][data-hook-message]`, 1},
	{"the links, with a message's, a trail's, a panel's, a fold's and a pagination's", "a.lw-link[href]", 17},
	{"the current link", `.lw-link[aria-current="page"]`, 1},
	{"the links in a sentence", `.lw-link[data-variant="inline"]`, 4},
	{"the link that leaves", `.lw-link[target="_blank"][rel="noopener noreferrer"]`, 1},
	{"the link that stands as a neutral button", `a.lw-button[data-variant="neutral"][href="#rules"]`, 1},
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
	{"the sets of tabs, each named", "nav.lw-tabs[aria-label] > ul", 3},
	{"the tabs, each a link to its view", `.lw-tabs a[data-part="tab"][href]`, 10},
	{"the open view of each set", `.lw-tabs a[data-part="tab"][aria-current="page"]`, 3},
	{"the views that say how many they hold", `.lw-tabs [data-part="label"] + [data-part="count"]`, 4},
	{"the views on a heading's row, as a segmented control", `nav.lw-tabs[data-variant="segmented"] a[data-part="tab"]`, 2},
	{"the tab bar, named, its tabs then New tab", `nav.lw-tabbar[aria-label="Open tabs"] > ul[data-part="tabs"] + a[data-part="new"][aria-label="New tab"]`, 1},
	{"the open places, each a link and its Close", `.lw-tabbar > ul > li[data-part="tab"] > a[data-part="link"][href] + button[data-part="close"][aria-label^="Close "]`, 5},
	{"the place in front", `.lw-tabbar > ul a[data-part="link"][aria-current="page"]`, 2},
	{"the places with an icon in the object's colour", `.lw-tabbar > ul a[data-part="link"] > [data-part="icon"][data-color="blue"] svg.lw-icon`, 2},
	{"the place whose icon is an emoji, written as text in the icon's box", `.lw-tabbar > ul a[data-part="link"] > [data-part="icon"] > span.lw-icon[data-size="sm"][data-emoji][aria-hidden="true"]`, 1},
	{"the sections that say what they are for, each named by its title", `section.lw-section[aria-labelledby] > h2[data-part="title"] + [data-part="text"] + [data-part="body"]`, 3},
	{"the pairs of columns, each its two columns in their order", `div.lw-columns[id] > [data-part="start"]:first-child + [data-part="end"]:last-child`, 2},
	{"the pair that is two parts to three", `.lw-columns[data-variant="wide-end"]`, 1},
	{"the columns' parts, a section each", `.lw-columns > [data-part] > section.lw-section`, 4},
	{"the panels, each under its head", `section.lw-panel[aria-labelledby] > header[data-part="head"] + [data-part="body"]`, 2},
	{"the panel's count and its way to the whole", `.lw-panel [data-part="count"] + [data-part="more"] a.lw-link[data-variant="inline"]`, 1},
	{"the cards", `section.lw-card[aria-labelledby] > header[data-part="head"] + [data-part="body"]`, 2},
	{"the card's sentence on what it holds", `.lw-card > [data-part="head"] > h2 + [data-part="text"]`, 1},
	{"the lists of facts", "dl.lw-keyvalue", 7},
	{"a fact's row: its name, then its value", `.lw-keyvalue [data-part="row"] > dt[data-part="key"] ~ dd[data-part="value"]`, 17},
	{"a row's note, under its name", `.lw-keyvalue dt + dd[data-part="note"]`, 2},
	{"the values in the monospace face", `.lw-keyvalue [data-part="value"][data-variant="mono"]`, 6},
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

// devListWants are counted inside the lists' samples.
var devListWants = []devWant{
	{"the item lists, each naming its source", "section.lw-library[data-library][aria-label]", 6},
	{"the list in List", `section.lw-library[data-mode="list"]`, 1},
	{"the list in Cards", `section.lw-library[data-mode="cards"]`, 2},
	{"the head of the columns over every list with rows, with the box that ticks every row", `.lw-library > [data-part="head"] input[data-select-all][aria-label="Select all on this page"]`, 5},
	{"the bar's three display modes, each with its label", `.lw-librarybar[data-library-bar^="library-headlines-"] [data-part="mode"] > input[type="radio"]`, 3},
	{"the mode the list is printed in, checked", `.lw-librarybar input[value="headlines"][checked]`, 1},
	{"the opening destination defaults to the named pane", `.lw-librarybar [data-destination] input[value="pane"][aria-controls^="pane-region-"][checked]`, 1},
	{"the rows, each one a drag can take to the sidebar", `ul[data-part="rows"] > li.lw-row[data-row][draggable="true"]`, 19},
	{"the rows of notes, each carrying its kind", `.lw-row[data-type="note"]`, 5},
	{"the rows of links", `.lw-row[data-type="link"]`, 14},
	{"the links of a workpod's lines, each carrying its address for Open all links", `.lw-row[data-type="link"][data-address^="https://"]`, 6},
	{"the rows of the list that opens the pane, each asking for its own", `.lw-library[data-pane-target^="#pane-region-"] .lw-row[data-pane^="/dev/components/pane?id="]`, 5},
	{"the item open in the pane", `.lw-row[aria-current="true"]`, 1},
	{"the pinned items, each with its mark and its word", `.lw-row [data-part="pinned"] > svg[data-icon="pin"] + [data-part="hidden"]`, 5},
	{"each row's name, a link to the item's page", `.lw-row [data-part="text"] > a[data-part="name"][href^="#item-"]`, 19},
	{"each row's box, sent under its item's id", `.lw-row [data-part="select"] input[type="checkbox"][name="item"]`, 19},
	{"a note's drawing, in the place of a site's icon", `.lw-row [data-part="icon"] > svg[data-icon="note"]`, 5},
	{"a note's empty site", `.lw-row[data-type="note"] > [data-part="site"]:empty`, 5},
	{"each row's actions, hung from the end", `.lw-row [data-part="actions"] details.lw-dropdown[data-align="end"]`, 23},
	{"the pagination under the list", ".lw-library > nav.lw-pagination", 1},
	{"what an empty source says", ".lw-library > .lw-emptystate", 1},
	{"the pane, in its region, named by its title", `[data-pane-region] > aside.lw-pane[data-pane-item][aria-labelledby]`, 1},
	{"the pane's title, which takes the focus when it opens", `.lw-pane h2[data-part="title"][tabindex="-1"]`, 1},
	{"the pane's close", `.lw-pane button[data-pane-close][aria-label="Close details"]`, 1},
	{"the site, which leaves Linkwy in a new tab", `.lw-pane a[data-part="site"][target="_blank"][rel="noopener noreferrer"]`, 1},
	{"the pane's facts", `.lw-pane dl[data-part="facts"] > [data-part="fact"] > dt + dd`, 5},
	{"what the item belongs to, each a link in its colour", `.lw-pane a[data-part="chip"][data-color] > [data-part="mark"]`, 2},
	{"a kind it belongs to none of", `.lw-pane [data-part="none"]`, 1},
	{"the pickers that add more, each in a dropdown", `.lw-pane .lw-dropdown > [data-part="panel"] > form.lw-picker[data-picker]`, 2},
	{"the pin and the delete, each sent with the token", `.lw-pane [data-part="actions"] [data-menu] form[method="post"] > input[name="_csrf"] + button[type="submit"]`, 3},
	{"the delete, set apart", `.lw-pane [data-part="actions"] [role="separator"] + li:last-child button[data-variant="danger"]`, 1},
	{"the pickers, each a form sent with the token", `form.lw-picker[data-picker][method="post"] > input[name="_csrf"]`, 3},
	{"each picker's filter, shown by the script, with its label", `.lw-picker [data-part="filter"][hidden] > label[for] + [data-part="search"] > input[type="search"][aria-controls]`, 3},
	{"the things to tick, each a box with its label", `.lw-picker [data-part="option"] .lw-checkbox input[type="checkbox"] + [data-part="text"] > label`, 13},
	{"each thing's colour", `.lw-picker [data-part="option"] > [data-part="mark"][data-color]`, 13},
	{"a catalog one level down its tree", `.lw-picker [data-part="option"][data-depth="1"]`, 1},
	{"the things the item belongs to, ticked", ".lw-picker input[checked]", 3},
	{"what each picker says when nothing matches, until then hidden", `.lw-picker [data-part="nomatch"][role="status"][hidden]`, 3},
	{"the drag order's items, each with its id", `.lw-sortable ul[data-sortable][aria-label] > li[data-sortable-item][data-id]`, 4},
	{"each item's handle", `.lw-sortable [data-part="handle"] > svg[data-icon="sortable"]`, 4},
	{"the moves, none up from the first and none down from the last", `.lw-sortable form[method="post"] > button[role="menuitem"]`, 6},
	{"the forms that send a new order, by htmx", `form[data-sortable-form][hidden][hx-post][hx-swap="none"] > input[name="_csrf"]`, 2},
	{"the tags' rows, a drag order", `.lw-table tbody[data-sortable] > tr[data-sortable-item][data-id]`, 3},
	{"each tag's handle, in its own column", `.lw-table tr[data-sortable-item] > td[data-part="handle"]:first-child`, 3},
	{"each tag's colour, name and description", `.lw-table th[scope="row"] .lw-tagrow[data-color] > [data-part="mark"] + [data-part="text"] > a[data-part="name"]`, 3},
	{"the tags that have a description", `.lw-tagrow [data-part="description"]`, 2},
	{"each tag's menu: Edit, the moves, Delete", `.lw-table tr[data-sortable-item] [role="menuitem"]`, 10},
	{"the rules list: what the rules do, the form that adds one, the table", `.lw-ruleslist > [data-part="lead"] + form.lw-form + .lw-table`, 1},
	{"the pattern a new rule takes, with its label", `.lw-ruleslist form.lw-form label[for] ~ input[name="pattern"], .lw-ruleslist form.lw-form input[name="pattern"]`, 1},
	{"the rules, each named by its pattern", `.lw-ruleslist tbody > tr > th[scope="row"][data-variant="mono"]`, 3},
	{"the active rules", `.lw-ruleslist .lw-badge[data-variant="success"]`, 2},
	{"the paused rule", `.lw-ruleslist .lw-badge[data-variant="warning"]`, 1},
}

// devShellWants are counted inside the shell's samples.
var devShellWants = []devWant{
	{"the two sidebars, each named", "aside.lw-sidebar[data-sidebar][aria-label]", 2},
	{"the admin area's badge, in its title bar", `.lw-titlebar [data-part="admin"] .lw-badge`, 1},
	{"the mark, which leads to linkwy.com in a new tab", `.lw-titlebar a[data-part="brand"][href="https://linkwy.com/"][target="_blank"][rel="noopener noreferrer"]`, 1},
	{"the admin area's mark, which leads nowhere", `.lw-titlebar span[data-part="brand"]`, 1},
	{"Add, the title bar's one accent button", `.lw-titlebar [data-part="add"] .lw-dropdown > summary[data-variant="accent"]`, 1},
	{"the search, which opens the palette, with its shortcut", `.lw-titlebar button[data-part="search"][data-palette-open^="palette-"][aria-haspopup="dialog"] > kbd[data-shortcut]`, 1},
	{"the places at the top, Back to the app among them", `.lw-sidebar nav[data-part="places"] > ul[data-part="items"] > li[data-part="entry"]`, 4},
	{"the titled groups", `.lw-sidebar section[data-part="section"][aria-label] > h2[data-part="title"]`, 6},
	{"the + that makes a catalog, named", `.lw-sidebar h2 > a[data-part="new"][aria-label="New catalog"]`, 1},
	{"the controls that open a level", `.lw-sidebar button[data-part="twist"][aria-controls][data-sidebar-twist][aria-label]`, 2},
	{"the level that holds the open page, open", `.lw-sidebar button[data-part="twist"][aria-expanded="true"]`, 1},
	{"the level that does not, closed", `.lw-sidebar ul[data-part="children"][hidden]`, 1},
	{"the room kept by a place with no level", `.lw-sidebar span[data-part="twist"]`, 5},
	{"the open page's place", `.lw-sidebar a[data-part="link"][aria-current="page"]`, 2},
	{"the places in their colour", `.lw-sidebar a[data-part="link"] [data-part="icon"][data-color]`, 12},
	{"the counts", `.lw-sidebar [data-part="count"]`, 11},
	{"the tags behind Show 2 more", `.lw-sidebar details[data-part="more"] li[data-part="entry"]`, 2},
	{"the settings, admin and account menu in the foot", `.lw-sidebar [data-part="foot"] > [data-part="foot-row"] > .lw-link + .lw-link + [data-part="space"] + .lw-dropdown[data-align="end"]`, 1},
	{"the compact mode control and the fold under them", `.lw-sidebar [data-part="foot-row"] > fieldset.lw-mode[data-size="compact"] + [data-part="space"] + button[data-sidebar-fold]`, 1},
	{"the control that folds each sidebar", `button[data-sidebar-fold][aria-pressed="false"][aria-label="Fold the sidebar"]`, 2},
	{"the bottom bar: two places, Add, two places", `nav.lw-bottombar[aria-label] > a[data-part="item"] + a[data-part="item"] + [data-part="add"] + a[data-part="item"] + a[data-part="item"]`, 1},
	{"the bottom bar's open place", `.lw-bottombar a[aria-current="page"]`, 1},
	{"the palette, named by its label", `dialog.lw-palette[data-palette][aria-labelledby] > label[data-part="label"][for]`, 1},
	{"the palette's field, which asks the source", `.lw-palette input[type="search"][role="combobox"][aria-controls][hx-get="/dev/components/search"][hx-target]`, 1},
	{"what the palette says before anything is typed", `.lw-palette [role="listbox"] > [data-part="hint"]`, 1},
	{"the mode controls, each named", "fieldset.lw-mode[data-mode-control] > legend", 3},
	{"the modes to choose", `.lw-mode label[data-part="option"] > input[type="radio"]`, 9},
	{"the mode as thumbnails: a form of its own with the token, the control naming where a choice is sent", `form[method="post"] > input[name="_csrf"] + fieldset.lw-mode[data-size="thumbnails"][data-mode-control][data-mode-save][data-mode-token]`, 1},
	{"its three thumbnails, each a radio button named mode with its drawing, its name and its note", `.lw-mode[data-size="thumbnails"] label[data-part="option"] > input[type="radio"][name="mode"] + [data-part="thumb"][data-mode] + [data-part="name"] + [data-part="note"]`, 3},
	{"the button that sends it with no script", `form > fieldset.lw-mode[data-size="thumbnails"] + noscript`, 1},
	{"the swatches, each naming its theme and hidden from a screen reader", `.lw-swatch[data-theme][aria-hidden="true"]`, 7},
	{"the theme select: its label, and the button named by the label and the theme in use", `.lw-themeselect > [data-part="label"][id] + [data-part="row"] > details.lw-dropdown[data-dropdown] > summary.lw-button[aria-haspopup="menu"][aria-labelledby] > [data-part="current"] > .lw-swatch + [data-part="label"]`, 1},
	{"its themes, each a form that sends the token and the theme's name", `.lw-themeselect .lw-menu form[method="post"] > input[name="_csrf"] + input[type="hidden"][name="theme"] + button[data-part="item"][role="menuitem"] > .lw-swatch`, 5},
	{"the way to manage them, a neutral button beside the select", `.lw-themeselect > [data-part="row"] > details.lw-dropdown + a.lw-button[data-variant="neutral"][href]`, 1},
	{"the theme in use, checked", `.lw-themeselect button[data-part="item"][aria-current="true"] > [data-part="check"]`, 1},
	{"the mode chosen", `.lw-mode input[value="system"][checked]`, 2},
	{"the clipboards, each saying when it copied", `.lw-clipboard[data-clipboard] > button[data-clipboard-value] + [data-part="done"][role="status"]`, 2},
	{"the value shown beside its button", `.lw-clipboard > code[data-part="value"]`, 1},
	{"the colour picker, named", `[data-samples="colorpicker"] fieldset.lw-colorpicker > legend`, 1},
	{"its thirteen colours, each named", `[data-samples="colorpicker"] .lw-colorpicker label[data-part="swatch"][data-color] > input[type="radio"][name="color"] + [data-part="mark"] + [data-part="label"]`, 13},
	{"the colour chosen", `[data-samples="colorpicker"] .lw-colorpicker input[value="teal"][checked]`, 1},
	{"the boards, each named", `section.lw-workspaceboard[data-variant="board"][aria-label]`, 4},
	{"the list of All workpods", `section.lw-workspaceboard[data-variant="list"][aria-label] > ul[data-part="cards"] > li > article.lw-workpodcard[data-variant="row"]`, 3},
	{"the cards on the boards, each named by its title", `.lw-workspaceboard[data-variant="board"] li[data-part="slot"] > article.lw-workpodcard[aria-labelledby] > header[data-part="head"] > h2[data-part="title"]`, 13},
	{"the card across the board", `li[data-part="slot"][data-size="full"] > .lw-workpodcard[data-size="full"]`, 1},
	{"the cards in a colour, which their rule takes", `.lw-workspaceboard[data-variant="board"] .lw-workpodcard[data-color]`, 11},
	{"the headers over their lines", `.lw-workpodcard section[data-part="group"][aria-label] > h3[data-part="header"] + ul[data-part="lines"]`, 2},
	{"the lines, each its item's name and site", `.lw-workpodcard li[data-part="line"][data-type][data-id] > [data-part="icon"] + a[data-part="name"][href^="#item-"] + [data-part="site"]`, 26},
	{"the notes among them, each with its drawing", `.lw-workpodcard li[data-part="line"][data-type="note"] > [data-part="icon"] > svg[data-icon="note"]`, 10},
	{"the card with nothing in it, which says so", `.lw-workpodcard [data-part="body"] > p[data-part="empty"]`, 1},
	{"Add on each card of the first board", `.lw-workpodcard [data-part="actions"] > .lw-dropdown > summary[aria-label^="Add to "]`, 4},
	{"the arranged board, a drag order", `.lw-workspaceboard ul[data-part="cards"][data-sortable] > li[data-sortable-item][data-id]`, 2},
	{"each arranged card's handle", `li[data-sortable-item] .lw-workpodcard > header > [data-part="handle"]:first-child`, 2},
	{"the form an arranged board sends its order with", `.lw-workspaceboard > form[data-sortable-form][hx-post]`, 1},
	{"each row's box, named", `.lw-workpodcard[data-variant="row"] > [data-part="select"] input[name="workpod"][aria-label]`, 3},
	{"each row's counts and day", `.lw-workpodcard[data-variant="row"] > [data-part="text"] > [data-part="meta"] ~ *, .lw-workpodcard[data-variant="row"] > [data-part="text"] + [data-part="date"]`, 3},
	{"the pinned workpods, each with its mark", `.lw-workpodcard [data-part="pinned"] > svg[data-icon="pin"]`, 2},
	{"the workspace with no workpod, which says so", ".lw-workspaceboard > .lw-emptystate", 1},
	{"the mark in each sidebar and each first run, in both its files", `.lw-mark > [data-for="light"] > svg[data-icon="logo"] + *, .lw-mark > [data-for="dark"] > svg[data-icon="logo-reverse"]`, 5},
	{"the icon picker beside its form's colour picker, in its colour", `form.lw-form > .lw-colorpicker + fieldset.lw-iconpicker[data-picker][data-iconpicker][data-color="red"] > legend`, 1},
	{"its filter, shown by the script, with its label", `.lw-iconpicker [data-part="filter"][hidden] > label[for] + [data-part="search"] > input[type="search"][aria-controls]`, 3},
	{"its None first, then the pack's icons, each named", `.lw-iconpicker [data-part="grid"] > [data-part="option"]:first-child > input[value=""] + label[for]`, 3},
	{"the pack's icons, the marks left out", `.lw-iconpicker [data-part="option"] > input[type="radio"][name="icon"][data-pack="Linkwy"] + label > svg.lw-icon + [data-part="label"]`, 270},
	{"the icon chosen", `.lw-iconpicker input[value="images"][checked]`, 2},
	{"the preview, in the colour and with the icon chosen", `.lw-iconpicker [data-part="preview"][data-color="red"] > [data-part="preview-icon"] > svg[data-icon="images"]`, 1},
	{"the fallback the fold and the preview show with None", `.lw-iconpicker > [data-part="preview"] + template[data-part="fallback"]`, 3},
	{"the folded pickers: the picker behind Change icon, a fold with no script", `.lw-iconpicker[data-folded] > details[data-part="fold"]:not([open]) > summary[data-part="now"] + [data-part="body"]`, 2},
	{"a fold's icon, its name over its pack, and Change icon", `summary[data-part="now"] > [data-part="now-icon"] + [data-part="now-words"] + .lw-button[data-part="change"]`, 2},
	{"the fold of a drawing chosen: the drawing in the object's colour", `.lw-iconpicker[data-color="teal"] [data-part="now-icon"] > svg[data-icon="images"]`, 1},
	{"the fold of an emoji: the emoji as text, no drawing chosen", `.lw-iconpicker[data-color="blue"] [data-part="now-icon"] > span.lw-icon[data-emoji]`, 1},
	{"the emoji's preview, as the sidebar shows it", `.lw-iconpicker [data-part="preview"][data-color="blue"] > [data-part="preview-icon"] > span.lw-icon[data-size="sm"][data-emoji]`, 1},
	{"each picker's emoji field, named after the icon's and told what it is", `.lw-iconpicker [data-part="emoji"] > label[for] + input[type="text"][name="icon_emoji"][aria-describedby] + [data-part="help"][id]`, 3},
	{"the emoji a picker holds", `.lw-iconpicker [data-part="emoji"] > input[value="🎬"]`, 1},
	{"each picker's recently used, filled by the script", `.lw-iconpicker [data-part="filter"] + [data-part="recent"][hidden] > [data-part="recent-title"][id] + [data-part="recent-items"][role="group"][aria-labelledby]`, 3},
	{"the notes, each named by its title", `article.lw-note[data-note][aria-labelledby]`, 6},
	{"the reading view's title, its Edit and its shortcut", `.lw-note[data-view="reading"] h1[data-part="title"] + [data-part="actions"] > a[data-note-toggle][data-variant="neutral"][aria-keyshortcuts] > kbd[data-shortcut-edit]`, 1},
	{"the chips of what a note belongs to", `.lw-note ul[data-part="chips"] > li > a[data-part="chip"][data-color]`, 6},
	{"On this page, a link a heading", `.lw-note nav[data-part="toc"][aria-label] details[open] li > a[href^="#"]`, 4},
	{"the headings On this page leads to", `.lw-note .lw-markdown h2[id]`, 4},
	{"the text's link in place of an outside picture", `.lw-markdown a[data-outside]`, 1},
	{"the editing view's title field, labelled", `.lw-note[data-view="editing"] [data-part="title-field"] > label[for] + input[name="title"][form]`, 2},
	{"the editing view's heading, kept for a screen reader, before its field", `.lw-note[data-view="editing"] h1[data-part="hidden"][id] + [data-part="title-field"]`, 2},
	{"the form that saves, to its own address, with the token", `.lw-note form[data-part="form"][data-note-save][action="#save"] > input[type="hidden"][name="_csrf"]`, 4},
	{"Save, the form's own button, before Done", `.lw-note[data-view="editing"] [data-part="actions"] > button[data-part="save"][type="submit"][form] + a[data-note-toggle]`, 4},
	{"what a save refused, over the editor, said at once", `.lw-note form[data-part="form"] > [data-part="error"][role="alert"] + .lw-editor`, 2},
	{"the save's state beside it, said to a screen reader", `.lw-note[data-view="editing"] [data-part="saved"][role="status"][data-state="saved"]`, 4},
	{"Done, the accent, with its shortcut", `.lw-note[data-view="editing"] a[data-note-toggle][data-variant="accent"] > kbd`, 5},
	{"a stylesheet's editing view: marked, its name a heading and no field", `.lw-note[data-view="editing"][data-stylesheet] h1[data-part="title"]`, 3},
	{"its editor, told its language, checking no spelling", `.lw-note[data-stylesheet] .lw-editor[data-editor][data-language="css"] > label[for] + textarea[name="content"][spellcheck="false"]`, 3},
	{"a stylesheet that is only read: a source that cannot be typed in", `.lw-note[data-stylesheet] .lw-editor[data-readonly] > textarea[readonly]`, 1},
	{"the editor's frame: the source, labelled, and its version", `.lw-note form[data-part="form"] > .lw-editor[data-editor] > label[for] + textarea[name="body"] + input[type="hidden"][name="version"][value="7"]`, 1},
	{"the first runs, each a form with its token", `form.lw-creator[data-creator][method="post"] > input[name="_csrf"]`, 3},
	{"their steps, the current one marked", `.lw-creator ol[data-part="steps"] > li[aria-current="step"]`, 3},
	{"the steps done", `.lw-creator ol[data-part="steps"] > li[data-done]`, 2},
	{"the groups of templates, each named", `.lw-creator fieldset[data-part="group"][aria-labelledby]`, 5},
	{"each group's box, shown by the script, its state said", `.lw-creator [data-part="group-box"][hidden] > input[aria-label][data-state]`, 5},
	{"the group all of whose templates are ticked", `.lw-creator [data-part="group-box"] > input[data-state="all"][checked]`, 2},
	{"the templates, each a box with its rules", `.lw-creator [data-part="template"][data-rules] > .lw-checkbox + [data-part="icon"] + [data-part="rules"]`, 12},
	{"the count of what is chosen", `.lw-creator [data-part="total"][data-noun="catalog"][role="status"]`, 2},
	{"Back, Skip and Next", `.lw-creator [data-part="bar"] > .lw-link + button[name="skip"] + button[data-variant="accent"]`, 2},
	{"the welcome, which offers no templates", `.lw-creator:not(:has([data-part="groups"])) [data-part="bar"] > button[data-variant="accent"]`, 1},
}

// TestDev_SearchAnswersWithItsGroups opens a database in a temporary folder.
func TestDev_SearchAnswersWithItsGroups(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionDesktop)
	c.Development = true
	router, err := NewRouter(c)
	require.NoError(t, err)
	search := func(typed string) *goquery.Document {
		response := tests.NewRequest(t, router, "/dev/components/search?q="+url.QueryEscape(typed)).Host(tests.DesktopHost).Do()
		require.Equal(t, http.StatusOK, response.Code)
		assert.NotContains(t, response.Body.String(), "<html")
		return response.Document()
	}

	found := search("go")
	groups := found.Find(`[role="group"]`)
	require.Equal(t, 2, groups.Length())
	assert.Equal(t, "Links", groups.Eq(0).Find(`[data-part="group-title"]`).Text())
	assert.Equal(t, "Catalogs", groups.Eq(1).Find(`[data-part="group-title"]`).Text())
	assert.Equal(t, "#item-1", found.Find(`a[role="option"]`).First().AttrOr("href", ""))
	assert.Equal(t, groups.Eq(0).AttrOr("aria-labelledby", ""), groups.Eq(0).Find("p").AttrOr("id", ""))

	assert.Equal(t, "Notes", search("accountant").Find(`[data-part="group-title"]`).Text())
	assert.Equal(t, "Nothing matches “zzz”.", search("zzz").Find(`[data-part="hint"][role="status"]`).Text())
	assert.Equal(t, 0, search("").Find(`[role="option"]`).Length())
}
