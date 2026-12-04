package webcomponents

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSidebarItem_OpensTheLevelThatHoldsTheOpenPage(t *testing.T) {
	tree := SidebarItem{ID: "movies", Children: []SidebarItem{
		{ID: "documentaries", Children: []SidebarItem{{ID: "nature", Current: true}}},
		{ID: "shorts"},
	}}
	assert.True(t, tree.Open(), "a level two down from the open page is closed")
	assert.True(t, tree.Children[0].Open())
	assert.False(t, tree.Children[1].Open())
	assert.False(t, SidebarItem{ID: "reading", Current: true}.Open(), "a place opens a level it does not have")
}

func TestSidebarSection_ShowsSomeThenTheRest(t *testing.T) {
	items := []SidebarItem{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}, {ID: "e"}}
	section := SidebarSection{Title: "Tags", Items: items, Shown: 3}
	assert.Equal(t, items[:3], section.Visible())
	assert.Equal(t, items[3:], section.Extra())
	assert.Equal(t, "Show 2 more", section.MoreLabel())

	for _, shown := range []int{0, 5, 8} {
		all := SidebarSection{Items: items, Shown: shown}
		assert.Equal(t, items, all.Visible(), "shown %d", shown)
		assert.Empty(t, all.Extra(), "shown %d", shown)
	}
}

func TestSidebar_TheAppsAndTheAdminAreas(t *testing.T) {
	app := NewSidebar("sidebar", "palette")
	assert.False(t, app.Admin)
	assert.Equal(t, "palette", app.Search)
	assert.Equal(t, "https://linkwy.com/", app.Home.Href)
	assert.True(t, app.Home.External, "the mark opens linkwy.com in the app's own window")

	admin := NewAdminSidebar("admin", "/dashboard")
	assert.True(t, admin.Admin)
	assert.Nil(t, admin.Home)
	assert.Empty(t, admin.Search)
	require.Len(t, admin.Places, 1)
	assert.Equal(t, SidebarItem{ID: "admin-back", Label: "Back to the app", Href: "/dashboard", Icon: "arrowleft"}, admin.Places[0])
}

func TestModeControl_ChoosesSystemWhenItIsGivenNoMode(t *testing.T) {
	chosen := func(control *ModeControl) []string {
		var out []string
		for _, option := range control.Options {
			if option.Checked {
				out = append(out, option.Value)
			}
		}
		return out
	}
	assert.Equal(t, []string{ModeDark}, chosen(NewModeControl("mode", ModeDark)))
	assert.Equal(t, []string{ModeSystem}, chosen(NewModeControl("mode", "sepia")))
	assert.Equal(t, []string{ModeSystem}, chosen(NewModeControl("mode", "")))
	control := NewModeControl("mode", ModeLight).AsCompact()
	assert.True(t, control.Compact)
	assert.Equal(t, []string{"mode-system", "mode-light", "mode-dark"}, []string{control.Options[0].ID, control.Options[1].ID, control.Options[2].ID})
}

func TestColorPicker_OffersThePalettesThirteen(t *testing.T) {
	picker := NewColorPicker("color", "color", "Colour", "teal")
	require.Len(t, picker.Options, 13)
	var chosen []string
	for _, option := range picker.Options {
		if option.Checked {
			chosen = append(chosen, option.Value)
		}
	}
	assert.Equal(t, []string{"teal"}, chosen)
	assert.Equal(t, ColorOption{ID: "color-lightgray", Value: "lightgray", Label: "Light gray"}, picker.Options[1])
	assert.True(t, NewColorPicker("color", "color", "Colour", "#ff0000").Options[0].Checked, "a colour not of the palette chooses another than gray")
}

func TestPalette_BottomBarAndClipboard(t *testing.T) {
	palette := NewPalette("palette", "/search")
	assert.Equal(t, [2]string{"palette-field", "palette-results"}, [2]string{palette.FieldID(), palette.ResultsID()})
	assert.NotEmpty(t, palette.Hint)

	add := NewDropdown(NewButton("Add").AsSquare("plus"), NewMenu("token"))
	bar := NewBottomBar("Main", add).AddStart(BottomItem{Label: "Library"}).AddStart(BottomItem{Label: "Dashboard"}).AddEnd(BottomItem{Label: "Catalogs"})
	assert.Len(t, bar.Start, 2)
	assert.Len(t, bar.End, 1)
	assert.Same(t, add, bar.Add)

	assert.False(t, NewClipboard("Copy the key", "lw_123").Shown)
	assert.True(t, NewClipboard("Copy the key", "lw_123").WithValueShown().Shown)
}

func TestModeControl_AsThumbnailsIsNeverCompact(t *testing.T) {
	control := NewModeControl("mode", ModeDark).AsCompact().AsThumbnails().WithSave("/settings/appearance/mode", "token")
	assert.True(t, control.Thumbnails)
	assert.False(t, control.Compact)
	assert.Equal(t, "/settings/appearance/mode", control.Save)
	for _, option := range control.Options {
		assert.NotEmpty(t, option.Note, option.Value)
	}
}

func TestThemeSelect_ShowsTheThemeInUse(t *testing.T) {
	assert.Empty(t, NewThemeSelect("theme", "Theme", "/theme", "theme", "token").Current(), "no theme")
	assert.Equal(t, "Linkwy", NewThemeSelect("theme", "Theme", "/theme", "theme", "token").Add("Linkwy", false).Add("Nord", false).Current(), "none marked: the first")
	chosen := NewThemeSelect("theme", "Theme", "/theme", "theme", "token").Add("Linkwy", false).Add("Nord", true)
	assert.Equal(t, "Nord", chosen.Current())
	assert.Equal(t, "theme-label", chosen.LabelID())
	assert.Nil(t, chosen.Manage)
	managed := chosen.WithManage("Manage themes", "/settings/appearance/themes")
	assert.True(t, managed.Manage.Button, "the way to manage them stands as a button")
	assert.Equal(t, "/settings/appearance/themes", managed.Manage.Href)
}
