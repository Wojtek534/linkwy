package webcomponents

// The kinds of a part, each the name of the component's template. A form's struct names one in a field's
// `kind` tag, or the field takes the kind of its Go type.
const (
	KindDivider        = "divider"
	KindCreator        = "creator"
	KindEditor         = "editor"
	KindIconPicker     = "iconpicker"
	KindMarkdown       = "markdown"
	KindNote           = "note"
	KindAutocomplete   = "autocomplete"
	KindBadge          = "badge"
	KindBottomBar      = "bottombar"
	KindButton         = "button"
	KindCard           = "card"
	KindCheckbox       = "checkbox"
	KindClipboard      = "clipboard"
	KindColorPicker    = "colorpicker"
	KindColumns        = "columns"
	KindCombobox       = "combobox"
	KindDropdown       = "dropdown"
	KindEmptyState     = "emptystate"
	KindField          = "field"
	KindFileUpload     = "fileupload"
	KindFold           = "fold"
	KindForm           = "form"
	KindKeyValue       = "keyvalue"
	KindLibrary        = "library"
	KindLibraryBar     = "librarybar"
	KindLink           = "link"
	KindLoading        = "loading"
	KindMessage        = "message"
	KindModeControl    = "mode"
	KindPagination     = "pagination"
	KindPalette        = "palette"
	KindPane           = "pane"
	KindPanel          = "panel"
	KindPicker         = "picker"
	KindRulesList      = "ruleslist"
	KindSection        = "section"
	KindSelect         = "select"
	KindSidebar        = "sidebar"
	KindSortable       = "sortable"
	KindSwatch         = "swatch"
	KindSwitch         = "switch"
	KindTable          = "table"
	KindTabs           = "tabs"
	KindTabBar         = "tabbar"
	KindTagRow         = "tagrow"
	KindTextArea       = "textarea"
	KindThemeSelect    = "themeselect"
	KindTitleBar       = "titlebar"
	KindWorkpodCard    = "workpodcard"
	KindWorkspaceBoard = "workspaceboard"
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
