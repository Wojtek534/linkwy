package handlers

import (
	"html/template"
	"strings"

	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// devNoteText is a sample note's text as the note's renderer would make it, its headings' ids ended by the
// sheet's mode. It is a literal of this file: nothing a user typed reaches it.
const devNoteText = `<p>To ask at the meeting on <strong>3 December</strong>. Bring the year's invoices and the Stripe export.</p>
<h2 id="invoices-MODE">Invoices</h2>
<ol><li>May the numbering restart each year, as <code>2026/001</code>, or must it run on?</li><li>Is a credit note numbered in the same series?</li></ol>
<h2 id="vat-MODE">VAT on software</h2>
<p>The studio buys three services from outside the EU. Which of them falls under the <em>reverse charge</em>?</p>
<table><thead><tr><th>Service</th><th>Billed from</th><th align="right">A month</th></tr></thead>
<tbody><tr><td>Hosting</td><td>United States</td><td align="right">€ 24.00</td></tr><tr><td>Design tool</td><td>United States</td><td align="right">€ 15.00</td></tr><tr><td>Domain names</td><td>Canada</td><td align="right">€ 4.20</td></tr></tbody></table>
<blockquote><p>A service bought from a business outside the EU is taxed where the buyer is.</p></blockquote>
<h2 id="dates-MODE">Dates to keep</h2>
<ul><li><input type="checkbox" checked disabled> <del>Send the November invoices</del></li><li><input type="checkbox" disabled> File the quarterly return by 25 January</li></ul>
<h2 id="links-MODE">Links</h2>
<p>The ministry's page on reverse charge: <a href="#">podatki.gov.pl/vat</a>. A picture stood here: <a href="#" data-outside>See the picture at example.com/invoice.png</a></p>
<pre><code>invoice 2026/014 · 1 840.00 PLN · paid 12 November</code></pre>`

// devNoteSource is the same note's Markdown, as its editor holds it.
const devNoteSource = `To ask at the meeting on **3 December**. Bring the year's invoices and the Stripe export.

## Invoices

1. May the numbering restart each year, as ` + "`2026/001`" + `, or must it run on?
2. Is a credit note numbered in the same series?

## Dates to keep

- [x] ~~Send the November invoices~~
- [ ] File the quarterly return by 25 January
`

// newDevContent builds one mode's samples of what the four chosen drawings need: the icon picker beside a
// colour picker, a note read and edited, and the first run's welcome and catalogs. The mode ends every id.
func newDevContent(mode, csrf string, icons []string) []devGroup {
	name := func(id string) string { return id + "-" + mode }
	edit := webcomponents.NewForm("#", csrf, "Save catalog").WithCancel("Cancel", "#").
		Add(webcomponents.KindColorPicker, webcomponents.NewColorPicker(name("catalog-color"), "color", "Colour", "red")).
		Add(webcomponents.KindIconPicker, webcomponents.NewIconPicker(name("catalog-icon"), "icon", "Icon", icons, "images").
			WithColor("red").WithPreview("Movies", "catalog"))
	foldedPick := webcomponents.NewForm("#", csrf, "Save catalog").WithCancel("Cancel", "#").
		Add(webcomponents.KindColorPicker, webcomponents.NewColorPicker(name("folded-color"), "color", "Colour", "teal")).
		Add(webcomponents.KindIconPicker, webcomponents.NewIconPicker(name("folded-icon"), "icon", "Icon", icons, "images").
			WithColor("teal").WithPreview("Movies", "catalog").AsFolded())
	emojiPick := webcomponents.NewForm("#", csrf, "Save tag").WithCancel("Cancel", "#").
		Add(webcomponents.KindColorPicker, webcomponents.NewColorPicker(name("emoji-color"), "color", "Colour", "blue")).
		Add(webcomponents.KindIconPicker, webcomponents.NewIconPicker(name("emoji-icon"), "icon", "Icon", icons, "🎬").
			WithColor("blue").WithPreview("Cinema", "tag").AsFolded())
	chips := func(note *webcomponents.Note) *webcomponents.Note {
		return note.WithTrail(webcomponents.NewTrail().Add("Notes", "#").Add("Questions for the accountant", "#")).
			WithMeta("Created 27 October 2026 · Edited 28 November 2026 · 2 min read").
			AddChip(webcomponents.NoteChip{Label: "Accounting", Href: "#", Color: "brown"}).
			AddChip(webcomponents.NoteChip{Label: "Studio", Href: "#", Color: "green"}).
			AddChip(webcomponents.NoteChip{Label: "Year-end close", Href: "#", Color: "blue", Icon: "workpod"})
	}
	// #nosec G203 -- the text is a literal of this file, the mode a word of this file.
	text := webcomponents.NewMarkdown(template.HTML(strings.ReplaceAll(devNoteText, "MODE", mode)))
	reading := chips(webcomponents.NewNote(name("note"), "Questions for the accountant")).
		WithText(text, webcomponents.NoteHeading{ID: name("invoices"), Label: "Invoices"}, webcomponents.NoteHeading{ID: name("vat"), Label: "VAT on software"},
			webcomponents.NoteHeading{ID: name("dates"), Label: "Dates to keep"}, webcomponents.NoteHeading{ID: name("links"), Label: "Links"}).
		WithToggle("#edit").WithActions(webcomponents.NewDropdown(webcomponents.NewButton("Note actions").AsSquare("ellipsis-horizontal"),
		webcomponents.NewMenu(csrf).AddLink("Export as Markdown", "#", "download").AddSeparator().AddDanger("Delete note", devToastPath+"?kind=undo", "trash")).WithAlignEnd())
	editing := chips(webcomponents.NewNote(name("note-editing"), "Questions for the accountant")).
		AsEditing(webcomponents.NewEditor(name("editor"), "body", "The note's Markdown", devNoteSource, "7")).WithToggle("#read").WithSave("#save", csrf)
	refused := webcomponents.NewNote(name("note-refused"), "").
		AsEditing(webcomponents.NewEditor(name("editor-refused"), "body", "The note's Markdown", devNoteSource, "6")).WithToggle("#read").WithSave("#save", csrf).
		WithErrors("", "This note was changed in another tab since you opened it. Reload the page to see that version, then edit again.")
	const devTheme = ".theme-dark {\n  --color-surface: #0f0f11;\n  --color-content: #e3e4e6;\n  --color-accent: #3e8fb0;\n}\n"
	stylesheet := webcomponents.NewNote(name("theme-editing"), "Night").AsStylesheet().
		WithTrail(webcomponents.NewTrail().Add("Appearance", "#").Add("Themes", "#")).
		AsEditing(webcomponents.NewEditor(name("theme-editor"), "content", "theme.css", devTheme, "dnbvxwdjd58d-2").WithLanguage("css")).WithToggle("#themes").WithSave("#save", csrf)
	scanned := webcomponents.NewNote(name("theme-refused"), "Night").AsStylesheet().
		AsEditing(webcomponents.NewEditor(name("theme-editor-refused"), "content", "theme.css", "@import \"more.css\";\n"+devTheme, "dnbvxwdjd58d-2").WithLanguage("css")).WithToggle("#themes").WithSave("#save", csrf).
		WithErrors("", "Line 1: an @import is not allowed: put the rules in this file. Nothing was saved.")
	shipped := webcomponents.NewNote(name("theme-shipped"), "Nord").AsStylesheet().
		AsEditing(webcomponents.NewEditor(name("theme-editor-shipped"), "content", "theme.css", devTheme, "").WithLanguage("css").AsReadOnly()).WithToggle("#themes")
	catalogs := webcomponents.NewCreator(1, "Welcome", "Catalogs", "Tags").
		WithText("Choose your catalogs", "Each catalog comes with rules that file a link into it by its address. Keep what you would use; you can change everything later.").
		WithForm("#", csrf).
		AddGroup(webcomponents.CreatorGroup{ID: name("group-work"), Name: "Productivity & Work", Description: "Cloud storage, documents, projects, meetings", Templates: []webcomponents.CreatorTemplate{
			webcomponents.NewCreatorTemplate(name("catalog"), "cloud", "Cloud Storage", "blue", "catalog", 4, true),
			webcomponents.NewCreatorTemplate(name("catalog"), "office", "Office & Documents", "blue", "catalog", 4, true),
			webcomponents.NewCreatorTemplate(name("catalog"), "projects", "Project Management", "blue", "catalog", 6, false),
		}}, "catalog").
		AddGroup(webcomponents.CreatorGroup{ID: name("group-fun"), Name: "Entertainment", Description: "Streaming, video, games, films", Templates: []webcomponents.CreatorTemplate{
			webcomponents.NewCreatorTemplate(name("catalog"), "streaming", "Streaming Services", "red", "catalog", 6, true),
			webcomponents.NewCreatorTemplate(name("catalog"), "movies", "Movies", "red", "catalog", 4, true),
		}}, "catalog").
		WithActions(webcomponents.NewLink("Back", "#"), webcomponents.NewButton("Skip catalogs").AsSubmit("skip", "catalogs"),
			webcomponents.NewButton("Next: tags").WithVariant(webcomponents.ButtonAccent).WithIconAfter("next").AsSubmit("", ""))
	folded := webcomponents.NewCreator(1, "Welcome", "Catalogs", "Tags").AsFolded().
		WithText("Choose your catalogs", "Each catalog comes with rules that file a link into it by its address. Keep what you would use; you can change everything later.").
		WithForm("#", csrf).
		AddGroup(webcomponents.CreatorGroup{ID: name("fold-work"), Name: "Productivity & Work", Description: "Office tools, project management, and collaboration", Templates: []webcomponents.CreatorTemplate{
			webcomponents.NewCreatorTemplate(name("catalog-fold"), "cloud", "Cloud Storage", "", "catalog", 4, true),
			webcomponents.NewCreatorTemplate(name("catalog-fold"), "office", "Office & Documents", "", "catalog", 4, true),
		}}, "catalog").
		AddGroup(webcomponents.CreatorGroup{ID: name("fold-software"), Name: "Software Development", Description: "Developer tools, code repositories, and programming resources", Templates: []webcomponents.CreatorTemplate{
			webcomponents.NewCreatorTemplate(name("catalog-fold"), "code", "Code Repositories", "", "catalog", 3, true),
			webcomponents.NewCreatorTemplate(name("catalog-fold"), "dev", "Developer Resources", "", "catalog", 7, false),
			webcomponents.NewCreatorTemplate(name("catalog-fold"), "hosting", "Cloud Hosting", "", "catalog", 5, false),
		}}, "catalog").
		AddGroup(webcomponents.CreatorGroup{ID: name("fold-news"), Name: "News & Media", Description: "News outlets, blogs, and media sources", Templates: []webcomponents.CreatorTemplate{
			webcomponents.NewCreatorTemplate(name("catalog-fold"), "news", "Major News", "", "catalog", 8, false),
			webcomponents.NewCreatorTemplate(name("catalog-fold"), "finance", "Financial & Business", "", "catalog", 6, false),
		}}, "catalog").
		WithActions(webcomponents.NewLink("Back", "#"), webcomponents.NewButton("Skip catalogs").AsSubmit("skip", "catalogs"),
			webcomponents.NewButton("Next: tags").WithVariant(webcomponents.ButtonAccent).WithIconAfter("next").AsSubmit("", ""))
	welcome := webcomponents.NewCreator(0, "Welcome", "Catalogs", "Tags").
		WithText("Welcome to Linkwy", "Linkwy keeps your links and notes, files them into catalogs by rules, and gathers them for the work at hand. Start with a few catalogs and tags, or with none.").
		WithForm("#", csrf).WithActions(nil, webcomponents.NewButton("Start with an empty library").AsSubmit("skip", "all"), webcomponents.NewButton("Get started").WithVariant(webcomponents.ButtonAccent).WithIconAfter("next").AsSubmit("", ""))
	return []devGroup{
		{"Icon picker", webcomponents.KindForm, []devSample{
			{"An object's colour and icon, as a catalog's edit asks them: the icons follow the colour, the preview follows both", edit},
			{"Folded, as an object's form shows it: the icon chosen by name and pack, the picker behind Change icon, the recently used over the grid once one was chosen", foldedPick},
			{"Folded, an emoji in a drawing's place: no drawing chosen, the emoji in the fold, the field and the preview", emojiPick},
		}},
		{"Note, its Markdown view and its editor", webcomponents.KindNote, []devSample{
			{"Reading: the text at the measure, On this page beside it, folded above it below 64 rem", reading},
			{"Editing: the title a field, Saved beside it, Save for a page with no script, the editor's frame in the form that saves", editing},
			{"Editing, a save refused: a note with no title, named Untitled note in its heading, and what was refused over the editor", refused},
			{"A stylesheet, editing: a theme's CSS, its name a heading and no field, the editor told its language", stylesheet},
			{"A stylesheet, a save refused: the scanner's words over the editor, with the line", scanned},
			{"A stylesheet that is only read: a theme the program ships, with no Save", shipped},
		}},
		{"Creator", webcomponents.KindCreator, []devSample{
			{"The first run's catalogs: a box each, a box a group, the count of what is chosen", catalogs},
			{"Folded: a group a row, its catalogs behind its fold, a group partly chosen open", folded},
			{"Its welcome, in the same frame: Get started, or start with nothing", welcome},
		}},
	}
}
