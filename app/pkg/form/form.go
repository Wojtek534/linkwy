// Package form reads a submitted form into a struct, checks it, and keeps what is wrong field by field, in the
// words the page prints beside each field.
package form

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

// The tags a form's struct carries: the name a field is sent under, and the words of its label.
const (
	TagName  = "form"
	TagLabel = "label"
	// TagValidate holds the rules a field is checked by, in the validator's own words.
	TagValidate = "validate"
)

// rules checks every form; it is safe for all requests at once and keeps what it learns of each struct.
var rules = validator.New(validator.WithRequiredStructEnabled())

// Submission is what one request sent: which fields were wrong, and why.
type Submission struct {
	errors map[string]string
}

// Submit reads the request's form into dest, a pointer to a struct, trims what was typed and checks it by the
// struct's rules. It fails only where the request is no form at all; a field that is wrong is the
// submission's own to tell.
func Submit(ctx echo.Context, dest any) (*Submission, error) {
	if err := (&echo.DefaultBinder{}).BindBody(ctx, dest); err != nil {
		return nil, fmt.Errorf("reading the form: %w", err)
	}
	trim(reflect.ValueOf(dest))
	s := &Submission{errors: map[string]string{}}
	err := rules.Struct(dest)
	if err == nil {
		return s, nil
	}
	invalid, ok := errors.AsType[validator.ValidationErrors](err)
	if !ok {
		return nil, fmt.Errorf("checking the form: %w", err)
	}
	fields := reflect.TypeOf(dest).Elem()
	for _, failure := range invalid {
		field, ok := fields.FieldByName(failure.StructField())
		if !ok {
			continue
		}
		name := Name(field)
		if _, said := s.errors[name]; !said {
			s.errors[name] = message(Label(field), failure.Tag(), failure.Param())
		}
	}
	return s, nil
}

// Valid reports whether every field passed.
func (s *Submission) Valid() bool {
	return len(s.errors) == 0
}

// Errors returns what is wrong, by the name of each field that is.
func (s *Submission) Errors() map[string]string {
	return s.errors
}

// SetError marks a field wrong for a reason only the handler knows: an address already saved, a name taken.
func (s *Submission) SetError(field, message string) {
	s.errors[field] = message
}

// Name returns the name a struct's field is sent under: its form tag, or its own name in lower case.
func Name(field reflect.StructField) string {
	if name, _, _ := strings.Cut(field.Tag.Get(TagName), ","); name != "" {
		return name
	}
	return strings.ToLower(field.Name)
}

// Label returns the words of a struct field's label: its label tag, or its own name.
func Label(field reflect.StructField) string {
	if label := field.Tag.Get(TagLabel); label != "" {
		return label
	}
	return field.Name
}

// Required reports whether a struct's field must be filled, by its rules.
func Required(field reflect.StructField) bool {
	return slices.Contains(strings.Split(field.Tag.Get(TagValidate), ","), "required")
}

// trim cuts the spaces around every string the form filled, so that an answer of spaces alone is no answer.
func trim(dest reflect.Value) {
	if dest.Kind() != reflect.Pointer || dest.Elem().Kind() != reflect.Struct {
		return
	}
	fields := dest.Elem()
	for _, field := range fields.Fields() {
		if field.Kind() == reflect.String && field.CanSet() {
			field.SetString(strings.TrimSpace(field.String()))
		}
	}
}

// message says what is wrong with a field and how to put it right, from the rule it broke.
func message(label, rule, param string) string {
	switch rule {
	case "required":
		return label + " is needed."
	case "email":
		return "Enter an email address, as name@example.com."
	case "url", "http_url":
		return "Enter a web address, as https://example.com."
	case "max":
		return fmt.Sprintf("%s can be %s characters at most.", label, param)
	case "min":
		return fmt.Sprintf("%s needs %s characters at least.", label, param)
	case "oneof":
		return "Choose one of the choices of " + label + "."
	default:
		return label + " is not in the form it is asked in."
	}
}
