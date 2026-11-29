package webcomponents

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestField_DescribedBy(t *testing.T) {
	tests := []struct {
		name  string
		field *Field
		want  string
	}{
		{name: "nothing to describe it", field: NewField("title", "Title"), want: ""},
		{name: "its help", field: NewField("title", "Title").WithHelp("As it reads in a list."), want: "field-title-help"},
		{name: "its error", field: NewField("title", "Title").WithError("Enter a title."), want: "field-title-error"},
		{name: "its help, then its error", field: NewField("title", "Title").WithHelp("As it reads.").WithError("Enter a title."), want: "field-title-help field-title-error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.field.DescribedBy())
		})
	}
}

func TestNew_StartsEachComponentAtRest(t *testing.T) {
	button := NewButton("Add link")
	assert.Equal(t, ButtonNeutral, button.Variant)
	assert.Equal(t, "button", button.Type)
	assert.Equal(t, "submit", NewButton("Save changes").AsSubmit("action", "save").Type)

	field := NewField("address", "Address")
	assert.Equal(t, "field-address", field.ID)
	assert.Equal(t, FieldText, field.Type)
	assert.False(t, field.Optional, "a field is required unless it is marked optional")

	area := NewTextArea(NewField("description", "Description").AsOptional()).WithRows(6)
	assert.Equal(t, 6, area.Rows)
	assert.True(t, area.Optional, "a text area lost what its field was given")
}

func TestCheckbox_WithValue_GivesEachBoxOfANameItsOwnID(t *testing.T) {
	red := NewCheckbox("color", "Red").WithValue("red")
	blue := NewCheckbox("color", "Blue").WithValue("blue")
	assert.Equal(t, "field-color-red", red.ID)
	assert.Equal(t, "field-color-blue", blue.ID)
	assert.Equal(t, "field-color-red-error", red.ErrorID())
	assert.Equal(t, "true", NewCheckbox("agree", "I agree").Value)
}

func TestMenu_KeepsItsEntriesInTheirOrder(t *testing.T) {
	menu := NewMenu("token").
		AddLink("Open", "/links/7", "external").AddCurrent("List", "?display=list", "").AddAction("Pin", "/links/7/pin", "pin").
		AddSeparator().AddDanger("Move to the trash", "/links/7/trash", "trash")

	dropdown := NewDropdown(NewButton("More actions").AsSquare("ellipsis-horizontal"), menu).WithAlignEnd()
	assert.True(t, dropdown.AlignEnd)
	assert.True(t, dropdown.Trigger.Square)
	assert.Same(t, menu, dropdown.Menu)
	assert.Equal(t, []MenuItem{
		{Label: "Open", Href: "/links/7", Icon: "external"},
		{Label: "List", Href: "?display=list", Current: true},
		{Label: "Pin", Action: "/links/7/pin", Icon: "pin"},
		{Separator: true},
		{Label: "Move to the trash", Action: "/links/7/trash", Icon: "trash", Danger: true},
	}, menu.Items)
}

func TestConfirm_SaysTheActionOnItsButtons(t *testing.T) {
	confirm := NewConfirm("delete-reading", "Delete the catalog Reading?", "Its 12 links stay.", "/catalogs/3/delete", "token", "Delete catalog")
	assert.Equal(t, "Delete catalog", confirm.Submit.Label)
	assert.Equal(t, ButtonDanger, confirm.Submit.Variant)
	assert.Equal(t, "submit", confirm.Submit.Type)
	assert.Equal(t, "Cancel", confirm.Cancel.Label)
	assert.Equal(t, ButtonNeutral, confirm.Cancel.Variant)
	assert.True(t, confirm.Cancel.Autofocus, "a confirm opens with the focus on the action that deletes")
	assert.False(t, confirm.Submit.Autofocus)
	assert.Equal(t, "delete-reading-title", confirm.TitleID())
}

func TestDialog_TurnsItsFormsWayOutIntoTheButtonThatClosesIt(t *testing.T) {
	form := NewForm("/catalogs/3/rename", "token", "Rename catalog").WithCancel("Cancel", "/catalogs/3")
	dialog := NewDialog("rename", "Rename the catalog Reading", form).WithText("Its links keep their place.")

	assert.Nil(t, dialog.Form.Cancel, "a dialog's form leads away by a link")
	require.NotNil(t, dialog.Form.Close)
	assert.True(t, dialog.Form.Close.Closes)
	assert.Equal(t, "button", dialog.Form.Close.Type, "the way out sends the form")
	assert.Equal(t, ButtonAccent, dialog.Form.Submit.Variant)
	assert.Equal(t, "rename-title", dialog.TitleID())
	assert.Equal(t, "rename-text", dialog.TextID())
}

func TestMessage_Urgent(t *testing.T) {
	assert.False(t, NewMessage("A new release is ready", "").Urgent())
	assert.False(t, NewMessage("No backup folder is set", "").WithVariant(MessageWarning).Urgent())
	assert.True(t, NewMessage("The last backup failed", "").WithVariant(MessageDanger).Urgent(), "a failure waits its turn")
	assert.True(t, NewMessage("See", "").WithLink("what is new", "/releases").Link.Inline, "a message's link stands in a sentence")
}

func TestToast_IsWrittenAsTheEventCarriesIt(t *testing.T) {
	plain, err := json.Marshal(NewToast("The link was saved."))
	require.NoError(t, err)
	assert.JSONEq(t, `{"variant":"success","text":"The link was saved."}`, string(plain))

	undo, err := json.Marshal(NewToast("3 links moved to the trash.").WithVariant(ToastInfo).WithAction("Undo", "/trash/undo"))
	require.NoError(t, err)
	assert.JSONEq(t, `{"variant":"info","text":"3 links moved to the trash.","actionLabel":"Undo","actionUrl":"/trash/undo"}`, string(undo))
}
