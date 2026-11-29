package webcomponents

// The kinds of a part, each the name of the component's template. A form's struct names one in a field's
// `kind` tag, or the field takes the kind of its Go type.
const (
	KindAutocomplete = "autocomplete"
	KindBadge        = "badge"
	KindButton       = "button"
	KindCard         = "card"
	KindCheckbox     = "checkbox"
	KindCombobox     = "combobox"
	KindDropdown     = "dropdown"
	KindEmptyState   = "emptystate"
	KindField        = "field"
	KindFileUpload   = "fileupload"
	KindFold         = "fold"
	KindForm         = "form"
	KindKeyValue     = "keyvalue"
	KindLink         = "link"
	KindLoading      = "loading"
	KindMessage      = "message"
	KindPagination   = "pagination"
	KindPanel        = "panel"
	KindSection      = "section"
	KindSelect       = "select"
	KindSwitch       = "switch"
	KindTable        = "table"
	KindTabs         = "tabs"
	KindTextArea     = "textarea"
)

// Part is one component that stands inside another — a field of a form, a table in a panel, a button among a
// heading's actions — with the kind that says which template prints it.
type Part struct {
	Kind      string
	Component any
}

// NewPart returns the component as a part of its kind.
func NewPart(kind string, component any) *Part {
	return &Part{Kind: kind, Component: component}
}
