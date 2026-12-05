package webcomponents

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/templates"
)

// TestPart_EveryKindHasItsTemplate reads part.go and the templates built into the program.
func TestPart_EveryKindHasItsTemplate(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "part.go", nil, 0)
	require.NoError(t, err)
	var kinds []string
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || len(spec.Values) != 1 || !strings.HasPrefix(spec.Names[0].Name, "Kind") {
			return true
		}
		literal, ok := spec.Values[0].(*ast.BasicLit)
		require.True(t, ok, "%s is not a plain word", spec.Names[0].Name)
		kind, err := strconv.Unquote(literal.Value)
		require.NoError(t, err)
		kinds = append(kinds, kind)
		return true
	})
	require.NotEmpty(t, kinds)

	// The template that prints a part knows every kind, and no kind the Go side does not have.
	part, err := templates.Files.ReadFile("components/part.gohtml")
	require.NoError(t, err)
	var printed []string
	for _, match := range regexp.MustCompile(`eq \.Kind "([a-z]+)" \}\}\{\{ template "([a-z]+)" \.Component`).FindAllStringSubmatch(string(part), -1) {
		assert.Equal(t, match[1], match[2], "the kind %s is printed by another's template", match[1])
		printed = append(printed, match[1])
	}
	assert.ElementsMatch(t, kinds, printed)

	// Every kind is a component with a template of its own name.
	for _, kind := range kinds {
		body, err := templates.Files.ReadFile("components/" + kind + ".gohtml")
		if assert.NoError(t, err, "the kind %s has no template", kind) {
			assert.Contains(t, string(body), `{{ define "`+kind+`" -}}`)
		}
	}
}

func TestTabs_WithCurrentMarksOneView(t *testing.T) {
	tabs := NewTabs("Movies views").AddCounted("Items", "/catalogs/3", 75).AddCounted("Rules", "/catalogs/3/rules", 0).Add("About", "/catalogs/3/about")
	assert.Equal(t, []Tab{
		{Label: "Items", Href: "/catalogs/3", Count: "75"},
		{Label: "Rules", Href: "/catalogs/3/rules", Count: "0"},
		{Label: "About", Href: "/catalogs/3/about"},
	}, tabs.Items, "a list with nothing in it still shows its count")

	tabs.WithCurrent("/catalogs/3/rules")
	assert.Equal(t, []bool{false, true, false}, []bool{tabs.Items[0].Current, tabs.Items[1].Current, tabs.Items[2].Current})
	tabs.WithCurrent("/catalogs/3")
	assert.Equal(t, []bool{true, false, false}, []bool{tabs.Items[0].Current, tabs.Items[1].Current, tabs.Items[2].Current}, "two views are open at once")
}

func TestTrail_TheLastPlaceIsTheOpenPage(t *testing.T) {
	trail := NewTrail().Add("All items", "/library").Add("Movies", "/catalogs/3").Add("Documentaries", "/catalogs/9")
	require.Len(t, trail.Items, 3)
	assert.False(t, trail.Items[0].Current)
	assert.False(t, trail.Items[1].Current, "a place above the page is marked as the page")
	assert.True(t, trail.Items[2].Current)
	assert.Empty(t, NewTrail().Items)
}

func TestHeading_KeepsItsActionsInReadingOrder(t *testing.T) {
	add := NewButton("Sub-catalog")
	more := NewDropdown(NewButton("More actions").AsSquare("ellipsis-horizontal"), NewMenu("token"))
	heading := NewHeading("Movies").WithIcon("catalog", "red").WithCount("75 items | 4 rules").
		WithTrail(NewTrail().Add("All items", "/library").Add("Movies", "/catalogs/3")).
		AddAction(KindButton, add).AddAction(KindDropdown, more)

	assert.Equal(t, "catalog", heading.Icon)
	assert.Equal(t, "red", heading.Color)
	assert.Equal(t, []Part{{Kind: KindButton, Component: add}, {Kind: KindDropdown, Component: more}}, heading.Actions)
	assert.Nil(t, NewHeading("Dashboard").Trail, "a page with no parent shows a trail")
}

func TestColumns_KeepEachColumnsPartsInTheirOrder(t *testing.T) {
	in, backups, out := NewSection("in", "Into Linkwy"), NewTable("Backups"), NewSection("out", "Out of Linkwy")
	halves := NewColumns("transfer").AddStart(KindSection, in).AddStart(KindTable, backups).AddEnd(KindSection, out)
	assert.Equal(t, "transfer", halves.ID)
	assert.Equal(t, []Part{{Kind: KindSection, Component: in}, {Kind: KindTable, Component: backups}}, halves.Start)
	assert.Equal(t, []Part{{Kind: KindSection, Component: out}}, halves.End)
	assert.False(t, halves.WideEnd, "a pair of columns is two halves unless it is made two parts to three")
	assert.True(t, NewColumns("preview").AsWideEnd().WideEnd)
}

func TestBoxes_NameTheirTitleAndKeepTheirBody(t *testing.T) {
	facts := NewKeyValue().Add("Edition", "Desktop")
	section := NewSection("backup", "Backup").WithText("Once a day.").Add(KindKeyValue, facts)
	assert.Equal(t, "backup-title", section.TitleID())
	assert.Equal(t, []Part{{Kind: KindKeyValue, Component: facts}}, section.Body)

	panel := NewPanel("pinned", "Pinned links").WithIcon("pin").WithCount("19").WithMore("All 19 pinned links", "/library/pinned")
	assert.Equal(t, "pinned-title", panel.TitleID())
	assert.True(t, panel.More.Inline, "the way to the whole is not underlined at rest")
	assert.Empty(t, panel.Body)

	card := NewCard("about", "This Linkwy").WithText("What runs here.").Add(KindKeyValue, facts)
	assert.Equal(t, "about-title", card.TitleID())
	assert.Len(t, card.Body, 1)

	fold := NewFold("advanced", "Advanced")
	assert.False(t, fold.Open, "a fold starts open")
	assert.True(t, fold.WithCount("3").AsOpen().Open)
	assert.Equal(t, "advanced-title", fold.TitleID())
}

func TestKeyValue_WithNoteSpeaksOfTheLastRow(t *testing.T) {
	run := NewButton("Run backup")
	list := NewKeyValue().WithNote("Nothing to note yet.").
		Add("Edition", "Desktop").AddMono("Version", "1.2.0").WithNote("Checked today.").
		AddControl("Backup", "Writes a copy.", KindButton, run)
	assert.Equal(t, []KeyValueRow{
		{Key: "Edition", Value: "Desktop"},
		{Key: "Version", Value: "1.2.0", Mono: true, Note: "Checked today."},
		{Key: "Backup", Note: "Writes a copy.", Control: &Part{Kind: KindButton, Component: run}},
	}, list.Rows)
}

func TestTable_SetsItsColumnsAndCells(t *testing.T) {
	empty := NewEmptyState("No rules yet", "A rule files a link.")
	table := NewTable("Rules of Movies").WithSort("/ignored", SortAscending).
		AddColumn("Pattern").WithSort("?sort=pattern", SortAscending).AddColumn("Match").AddNumeric("Links").AddActions("Actions").
		AddRow(MonoCell("arte.tv"), MutedCell("Domain"), TextCell("41"), PartCell(KindBadge, NewBadge("Active"))).
		AddRow(LinkCell("imdb.com", "/rules/7"), MutedCell("Domain"), TextCell("8")).
		WithEmpty(empty)

	assert.Equal(t, []TableColumn{
		{Label: "Pattern", SortHref: "?sort=pattern", Sort: SortAscending},
		{Label: "Match"},
		{Label: "Links", Numeric: true},
		{Label: "Actions", Actions: true},
	}, table.Columns, "a sort set before any column lands on one")
	require.Len(t, table.Rows, 2)
	assert.True(t, table.Rows[0].Cells[0].Mono)
	assert.True(t, table.Rows[0].Cells[1].Muted)
	assert.Equal(t, KindBadge, table.Rows[0].Cells[3].Part.Kind)
	assert.Equal(t, "/rules/7", table.Rows[1].Cells[0].Href)
	assert.Same(t, empty, table.Empty)
}

func TestStates_EmptyFailedAndLoading(t *testing.T) {
	empty := NewEmptyState("No links yet", "Save a page.").WithIcon("link").WithAction(KindButton, NewButton("Add a link"))
	assert.False(t, empty.Failed)
	assert.Equal(t, "link", empty.Icon)
	assert.Equal(t, KindButton, empty.Action.Kind)

	failed := NewFailedState("The list could not be loaded", "Your links are safe.")
	assert.True(t, failed.Failed)
	assert.Equal(t, "danger", failed.Icon)
	assert.Nil(t, failed.Action)

	assert.Len(t, NewLoading("Loading links", 4).Lines(), 4)
	assert.Len(t, NewLoading("Loading links", 0).Lines(), 1, "a skeleton with no row keeps no size")

	pages := NewPagination(51, 100, 128).WithPrevious("?page=1").WithNext("?page=3")
	assert.Equal(t, [5]any{51, 100, 128, "?page=1", "?page=3"}, [5]any{pages.From, pages.To, pages.Total, pages.Previous, pages.Next})
	assert.Equal(t, BadgeNeutral, NewBadge("Domain").Variant)
	assert.Equal(t, BadgeSuccess, NewBadge("Active").WithVariant(BadgeSuccess).WithIcon("success").Variant)
}
