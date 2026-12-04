package webcomponents

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIconPicker_OffersThePackWithoutItsMarks(t *testing.T) {
	picker := NewIconPicker("icon", "icon", "Icon", []string{"book-open", "catalog", "logo", "logo-reverse", "filter"}, "book-open").
		WithColor("red").WithPreview("Movies", "catalog")
	require.Len(t, picker.Options, 3, "the program's marks are offered as an object's icon")
	assert.Equal(t, IconOption{ID: "icon-icon-book-open", Value: "book-open", Label: "Book open", Pack: "Linkwy", Checked: true}, picker.Options[0])
	assert.Equal(t, "icon-icon-filter", picker.Options[2].ID, "an icon's id is the filter's")
	assert.NotEqual(t, picker.FilterID(), picker.Options[2].ID)
	assert.False(t, picker.None.Checked)
	assert.Equal(t, "book-open", picker.Chosen())
	assert.Equal(t, "book-open", picker.PreviewIcon())

	none := NewIconPicker("icon", "icon", "Icon", []string{"book-open"}, "a-drawing-the-pack-lacks").WithPreview("Movies", "catalog")
	assert.True(t, none.None.Checked, "an icon the pack lacks is chosen")
	assert.Empty(t, none.Chosen())
	assert.Equal(t, "catalog", none.PreviewIcon(), "None previews another icon than the kind's")
	assert.Equal(t, "Linkwy", none.Pack)
	assert.Equal(t, "Other", none.WithPack("Other").Pack)
}

func TestNote_HasTwoViews(t *testing.T) {
	note := NewNote("note", "Questions").WithMeta("2 min read").AddChip(NoteChip{Label: "Studio", Color: "green"}).
		WithText(NewMarkdown("<p>Text</p>"), NoteHeading{ID: "invoices", Label: "Invoices"}).WithToggle("/note/3/edit")
	assert.False(t, note.Editing())
	assert.Equal(t, NoteReading, note.View)
	assert.Len(t, note.Headings, 1)
	assert.Equal(t, "note-title", note.TitleID())

	editor := NewEditor("editor", "body", "The note's Markdown", "# Questions", "7")
	note.AsEditing(editor)
	assert.True(t, note.Editing())
	assert.Same(t, editor, note.Editor)
	assert.Equal(t, "7", editor.Version)

	// The editing view saves to an address of its own, with the token, and says what a save refused.
	note.WithSave("/note/3/save", "token").WithErrors("Title is too long.", "")
	assert.Equal(t, "/note/3/save", note.Save)
	assert.Equal(t, "token", note.CSRF)
	assert.Equal(t, "Title is too long.", note.TitleError)
	assert.Empty(t, note.TextError)
	assert.Equal(t, "Questions", note.Heading())
	assert.Equal(t, NoteUntitled, NewNote("new", "").Heading(), "a note with no title still names its page")
}

func TestCreator_CountsWhatIsChosen(t *testing.T) {
	creator := NewCreator(1, "Welcome", "Catalogs", "Tags")
	assert.Equal(t, []CreatorStep{{Label: "1 · Welcome", Done: true}, {Label: "2 · Catalogs", Current: true}, {Label: "3 · Tags"}}, creator.Steps)
	assert.True(t, creator.Welcome(), "a step with no group offers templates")

	work := CreatorGroup{ID: "work", Name: "Productivity & Work", Templates: []CreatorTemplate{
		NewCreatorTemplate("catalog", "cloud", "Cloud Storage", "blue", "catalog", 4, true),
		NewCreatorTemplate("catalog", "office", "Office & Documents", "blue", "catalog", 1, false),
	}}
	fun := CreatorGroup{ID: "fun", Name: "Entertainment", Templates: []CreatorTemplate{NewCreatorTemplate("catalog", "movies", "Movies", "red", "catalog", 4, true)}}
	none := CreatorGroup{ID: "none", Templates: []CreatorTemplate{NewCreatorTemplate("catalog", "maps", "Maps", "orange", "catalog", 1, false)}}
	creator.AddGroup(work, "catalog").AddGroup(fun, "catalog").AddGroup(none, "catalog")
	assert.False(t, creator.Welcome())
	assert.Equal(t, [3]string{"some", "all", "none"}, [3]string{work.State(), fun.State(), none.State()})
	assert.Equal(t, 1, work.Chosen())
	assert.Equal(t, "2 catalogs and 8 rules chosen", creator.Total())
	assert.Equal(t, "field-catalog-cloud", work.Templates[0].Box.ID, "a template's box is a field of the form")

	single := NewCreator(2, "Welcome", "Catalogs", "Tags").AddGroup(CreatorGroup{Templates: []CreatorTemplate{NewCreatorTemplate("tag", "go", "Go", "teal", "tag", 1, true)}}, "tag")
	assert.Equal(t, "1 tag and 1 rule chosen", single.Total())
}

func TestCreator_FoldedOpensAGroupPartlyChosen(t *testing.T) {
	work := CreatorGroup{ID: "work", Templates: []CreatorTemplate{
		NewCreatorTemplate("catalog", "cloud", "Cloud Storage", "", "catalog", 4, true),
		NewCreatorTemplate("catalog", "office", "Office & Documents", "", "catalog", 1, false),
	}}
	all := CreatorGroup{ID: "all", Templates: []CreatorTemplate{NewCreatorTemplate("catalog", "movies", "Movies", "", "catalog", 4, true)}}
	none := CreatorGroup{ID: "none", Templates: []CreatorTemplate{NewCreatorTemplate("catalog", "maps", "Maps", "", "catalog", 2, false)}}
	assert.Equal(t, [3]bool{true, false, false}, [3]bool{work.Open(), all.Open(), none.Open()})
	assert.Equal(t, [3]int{5, 4, 2}, [3]int{work.Rules(), all.Rules(), none.Rules()})
	assert.Equal(t, [2]string{"5 rules", "1 rule"}, [2]string{work.RulesText(), CreatorGroup{Templates: []CreatorTemplate{NewCreatorTemplate("tag", "go", "Go", "", "tag", 1, false)}}.RulesText()})

	creator := NewCreator(1, "Welcome", "Catalogs", "Tags")
	assert.False(t, creator.Folded)
	assert.True(t, creator.AsFolded().AddGroup(work, "catalog").Folded)
}
