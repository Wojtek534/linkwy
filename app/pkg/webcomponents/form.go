package webcomponents

import (
	"fmt"
	"reflect"

	"github.com/wojtek534/linkwy/app/pkg/form"
)

// The tags a form's struct carries beside pkg/form's: what kind of control a field is, and its words.
const (
	tagKind         = "kind"
	tagHelp         = "help"
	tagPlaceholder  = "placeholder"
	tagAutocomplete = "autocomplete"
	tagWidth        = "width"
	tagAccept       = "accept"
	tagSource       = "source"
)

// FormError is one thing to put right, with the id of the control it stands beside.
type FormError struct {
	ID      string
	Message string
}

// FormHidden is one value a form sends back as it was given it.
type FormHidden struct {
	Name  string
	Value string
}

// Form is a set of questions sent together. Its action stays enabled: pressed with something missing, the form
// comes back with what is missing said beside each field, listed at its top, and the first of them in focus.
type Form struct {
	// Action is the address the form is sent to.
	Action string
	// CSRF is the request's forgery token, which the form sends back.
	CSRF string
	// Multipart says the form carries a file.
	Multipart bool
	// Hidden are the values the form sends back as it was given them, which nobody is asked.
	Hidden []FormHidden
	// Parts are the form's components, in the order they are asked.
	Parts []Part
	// Errors lists what is wrong, in the parts' order.
	Errors []FormError
	// Submit is the form's action.
	Submit *Button
	// Cancel leads away without sending, where the form has such a way.
	Cancel *Link
	// Close closes the dialog the form stands in, in the place of Cancel; NewDialog sets it.
	Close *Button
}

// NewForm returns a form sent to the action, whose button reads the submit's words.
func NewForm(action, csrf, submit string) *Form {
	return &Form{Action: action, CSRF: csrf, Submit: NewButton(submit).WithVariant(ButtonAccent).AsSubmit("", "")}
}

// WithHidden adds values the form sends back under a name, one field a value.
func (c *Form) WithHidden(name string, values ...string) *Form {
	for _, value := range values {
		c.Hidden = append(c.Hidden, FormHidden{Name: name, Value: value})
	}
	return c
}

// AsDanger makes the form's action one that deletes: set apart, and never filled.
func (c *Form) AsDanger() *Form {
	c.Submit.WithVariant(ButtonDanger)
	return c
}

// WithCancel adds the way out that sends nothing.
func (c *Form) WithCancel(label, href string) *Form {
	c.Cancel = NewLink(label, href)
	return c
}

// Add puts a component at the form's end. A field's error joins the list at the top, and the first field in
// error takes the focus.
func (c *Form) Add(kind string, component any) *Form {
	c.Parts = append(c.Parts, Part{Kind: kind, Component: component})
	var field *Field
	switch part := component.(type) {
	case *Field:
		field = part
	case *TextArea:
		field = part.Field
	case *Select:
		field = part.Field
	case *Combobox:
		field = part.Field
	case *Autocomplete:
		field = part.Field
	case *FileUpload:
		field = part.Field
		c.Multipart = true
	case *Checkbox:
		if part.Error != "" {
			c.Errors = append(c.Errors, FormError{ID: part.ID, Message: part.Error})
		}
	}
	if field != nil && field.Error != "" {
		field.Autofocus = len(c.Errors) == 0
		c.Errors = append(c.Errors, FormError{ID: field.ID, Message: field.Error})
	}
	return c
}

// From adds one component for each field of values, a struct or a pointer to one, as its tags describe it:
// `form` its name, `label` its words, `validate` whether it is required, `kind` its control, and `help`,
// `placeholder`, `autocomplete`, `width`, `accept` and `source` where the control takes them. errors are the
// submission's, by field name; options are a select's or a combobox's choices, by field name. It fails on a
// kind no component has.
func (c *Form) From(values any, errors map[string]string, options map[string][]Option) (*Form, error) {
	value := reflect.Indirect(reflect.ValueOf(values))
	if value.Kind() != reflect.Struct {
		return nil, fmt.Errorf("a form is built from a struct, not from %T", values)
	}
	for i := range value.NumField() {
		described := value.Type().Field(i)
		if !described.IsExported() {
			continue
		}
		name := form.Name(described)
		kind := described.Tag.Get(tagKind)
		if kind == "" && value.Field(i).Kind() == reflect.Bool {
			kind = KindCheckbox
		}
		if kind == KindCheckbox || kind == KindSwitch {
			c.addToggle(kind, name, described, value.Field(i), errors[name])
			continue
		}
		field := NewField(name, form.Label(described)).
			WithValue(fmt.Sprint(value.Field(i).Interface())).
			WithHelp(described.Tag.Get(tagHelp)).
			WithPlaceholder(described.Tag.Get(tagPlaceholder)).
			WithAutocomplete(described.Tag.Get(tagAutocomplete)).
			WithWidth(FieldWidth(described.Tag.Get(tagWidth))).
			WithError(errors[name])
		field.Optional = !form.Required(described)
		switch kind {
		case "", KindField:
			c.Add(KindField, field)
		case FieldEmail, FieldPassword, FieldNumber, FieldURL, FieldSearch, FieldDate:
			c.Add(KindField, field.WithType(kind))
		case KindTextArea:
			c.Add(kind, NewTextArea(field))
		case KindSelect:
			c.Add(kind, NewSelect(field, options[name]...))
		case KindCombobox:
			c.Add(kind, NewCombobox(field, options[name]...))
		case KindAutocomplete:
			c.Add(kind, NewAutocomplete(field, described.Tag.Get(tagSource)))
		case KindFileUpload:
			c.Add(kind, NewFileUpload(field.WithValue(""), described.Tag.Get(tagAccept)))
		default:
			return nil, fmt.Errorf("the field %s asks for the control %q, which no component is", described.Name, kind)
		}
	}
	return c, nil
}

// addToggle adds a checkbox or a switch for a field that is yes or no.
func (c *Form) addToggle(kind, name string, described reflect.StructField, value reflect.Value, message string) {
	on := value.Kind() == reflect.Bool && value.Bool()
	if kind == KindSwitch {
		toggle := NewSwitch(name, form.Label(described)).WithHelp(described.Tag.Get(tagHelp))
		toggle.On = on
		c.Add(kind, toggle)
		return
	}
	box := NewCheckbox(name, form.Label(described)).WithHelp(described.Tag.Get(tagHelp)).WithError(message)
	box.Checked = on
	c.Add(kind, box)
}
