package webcomponents

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sampleForm is a form as a handler declares one: a field of each kind the builder knows.
type sampleForm struct {
	Address string `form:"address" label:"Address" kind:"url" validate:"required,http_url" help:"The page the link opens." autocomplete:"url"`
	Title   string `form:"title" label:"Title" width:"medium"`
	Notes   string `form:"notes" label:"Notes" kind:"textarea"`
	Display string `form:"display" label:"Display" kind:"select" validate:"required"`
	Catalog string `form:"catalog" label:"Catalog" kind:"combobox"`
	Tag     string `form:"tag" label:"Tag" kind:"autocomplete" source:"/tags/suggest"`
	Pack    string `form:"pack" label:"Icon pack" kind:"fileupload" accept:".zip"`
	Pinned  bool   `form:"pinned" label:"Pin it"`
	Refetch bool   `form:"refetch" label:"Fetch the title" kind:"switch"`
	hidden  string
}

func TestForm_From_BuildsOneComponentAField(t *testing.T) {
	values := sampleForm{Address: "https://linkwy.com", Display: "list", Pinned: true, hidden: "never printed"}
	options := map[string][]Option{"display": {{Value: "list", Label: "List"}}, "catalog": {{Value: "go", Label: "Go"}}}
	form, err := NewForm("/links", "token", "Save link").WithCancel("Cancel", "/").From(&values, nil, options)
	require.NoError(t, err)

	kinds := make([]string, 0, len(form.Parts))
	for _, part := range form.Parts {
		kinds = append(kinds, part.Kind)
	}
	assert.Equal(t, []string{KindField, KindField, KindTextArea, KindSelect, KindCombobox, KindAutocomplete, KindFileUpload, KindCheckbox, KindSwitch}, kinds)
	assert.Empty(t, form.Errors)
	assert.True(t, form.Multipart, "a form with a file is sent in parts")
	assert.Equal(t, "submit", form.Submit.Type)
	assert.Equal(t, ButtonAccent, form.Submit.Variant)
	assert.False(t, form.Submit.Disabled, "a form's action is never disabled")
	assert.Equal(t, "/", form.Cancel.Href)

	address, ok := form.Parts[0].Component.(*Field)
	require.True(t, ok)
	assert.Equal(t, Field{
		ID: "field-address", Name: "address", Label: "Address", Help: "The page the link opens.", Type: FieldURL,
		Value: "https://linkwy.com", Autocomplete: "url",
	}, *address)
	title, ok := form.Parts[1].Component.(*Field)
	require.True(t, ok)
	assert.True(t, title.Optional, "a field with no rule that requires it is optional")
	assert.Equal(t, FieldMedium, title.Width)

	display, ok := form.Parts[3].Component.(*Select)
	require.True(t, ok)
	assert.Equal(t, "list", display.Value)
	assert.Equal(t, options["display"], display.Options)
	tag, ok := form.Parts[5].Component.(*Autocomplete)
	require.True(t, ok)
	assert.Equal(t, "/tags/suggest", tag.Source)
	pack, ok := form.Parts[6].Component.(*FileUpload)
	require.True(t, ok)
	assert.Equal(t, ".zip", pack.Accept)
	pinned, ok := form.Parts[7].Component.(*Checkbox)
	require.True(t, ok)
	assert.True(t, pinned.Checked)
	refetch, ok := form.Parts[8].Component.(*Switch)
	require.True(t, ok)
	assert.False(t, refetch.On)
}

func TestForm_From_ListsWhatIsWrongAndFocusesTheFirst(t *testing.T) {
	errors := map[string]string{"display": "Display is needed.", "notes": "Notes can be 2000 characters at most.", "pinned": "Tick the box to go on."}
	form, err := NewForm("/links", "token", "Save link").From(sampleForm{}, errors, nil)
	require.NoError(t, err)

	assert.Equal(t, []FormError{
		{ID: "field-notes", Message: "Notes can be 2000 characters at most."},
		{ID: "field-display", Message: "Display is needed."},
		{ID: "field-pinned", Message: "Tick the box to go on."},
	}, form.Errors, "the list is in the order the fields are asked")
	notes, ok := form.Parts[2].Component.(*TextArea)
	require.True(t, ok)
	assert.True(t, notes.Autofocus, "the first field in error does not take the focus")
	display, ok := form.Parts[3].Component.(*Select)
	require.True(t, ok)
	assert.False(t, display.Autofocus, "a second field asks for the focus")
}

func TestForm_From_RefusesWhatItCannotBuild(t *testing.T) {
	_, err := NewForm("/", "", "Save").From("no struct", nil, nil)
	require.ErrorContains(t, err, "built from a struct")

	_, err = NewForm("/", "", "Save").From(struct {
		When string `form:"when" kind:"calendar"`
	}{}, nil, nil)
	require.ErrorContains(t, err, `asks for the control "calendar"`)
}
