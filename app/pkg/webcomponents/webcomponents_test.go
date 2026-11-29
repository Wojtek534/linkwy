package webcomponents

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
