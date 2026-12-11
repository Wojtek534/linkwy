package domain

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// The names an archive's entries stand under. Every one is the program's own: none comes from a user.
const (
	ArchiveManifestFile   = "manifest.json"
	ArchiveLinksFile      = "links.json"
	ArchiveNotesFile      = "notes.json"
	ArchiveCatalogsFile   = "catalogs.json"
	ArchiveTagsFile       = "tags.json"
	ArchiveRulesFile      = "rules.json"
	ArchiveWorkpodsFile   = "workpods.json"
	ArchiveWorkspacesFile = "workspaces.json"
	ArchivePinsFile       = "pins.json"
	ArchiveSettingsFile   = "settings.json"
	ArchiveNotesDir       = "notes/"
	ArchivePagesDir       = "pages/"
	ArchiveSiteIconsDir   = "site-icons/"
	ArchiveThemesDir      = "themes/"
	ArchiveSnippetsDir    = "snippets/"
	ArchiveIconPacksDir   = "icon-packs/"
	ArchiveNoteEnding     = ".md"
	ArchiveSnippetEnding  = ".css"
)

const (
	// ArchiveMaxObjects is the most objects of one kind an archive may hold.
	ArchiveMaxObjects = 200_000
	// NoteContentMax is the most characters a note's text holds: the schema's own.
	NoteContentMax = 50_000

	catalogNameMax   = 100
	tagNameMax       = 25
	tagDescMax       = 150
	objectNameMax    = 150
	headingMax       = 250
	rulePatternMax   = 500
	siteMax          = 255
	archiveVersionMx = 100
)

// ErrArchive is what every refusal of an archive's content wraps.
var ErrArchive = errors.New("the archive is refused")

// ErrLibraryNotEmpty reports an archive's import into a library that holds something: an archive goes
// into an empty library, or in place of one.
var ErrLibraryNotEmpty = errors.New("the library is not empty")

// ArchiveIconEndings are the endings a site's icon may carry in an archive: the kinds of picture kept.
var ArchiveIconEndings = []string{"png", "ico", "jpg", "gif", "webp"}

// archiveSite is a site whose name can be a file's: letters, digits, dots and hyphens.
var archiveSite = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$`)

// ArchiveSiteFits reports whether a site's icon can stand in an archive under the site's name. A site
// that is an address with colons in it cannot, and its icon is left to be fetched again.
func ArchiveSiteFits(site string) bool {
	return len(site) <= siteMax && archiveSite.MatchString(site) && !strings.Contains(site, "..")
}

// WriteArchive writes the archive as one .zip: the manifest, with the format's number and the counts of
// what follows; a JSON file for every kind of object; a note's Markdown in a file of its own; the sites'
// icons; and the themes, the snippets and the icon packs as the folders they are. Every entry's name is
// the program's own or one the archive's checks let through. It writes what it is given: the caller
// validates.
func WriteArchive(w io.Writer, a *Archive) error {
	out := zip.NewWriter(w)
	manifest := a.Manifest
	manifest.Format, manifest.Counts = ArchiveFormat, a.Counts()
	documents := []struct {
		name    string
		records any
	}{
		{ArchiveManifestFile, manifest},
		{ArchiveLinksFile, orEmpty(a.Links)},
		{ArchiveNotesFile, orEmpty(a.Notes)},
		{ArchiveCatalogsFile, orEmpty(a.Catalogs)},
		{ArchiveTagsFile, orEmpty(a.Tags)},
		{ArchiveRulesFile, orEmpty(a.Rules)},
		{ArchiveWorkpodsFile, orEmpty(a.Workpods)},
		{ArchiveWorkspacesFile, orEmpty(a.Workspaces)},
		{ArchivePinsFile, orEmpty(a.Pins)},
		{ArchiveSettingsFile, a.Settings},
	}
	for _, document := range documents {
		content, err := json.Marshal(document.records)
		if err != nil {
			return fmt.Errorf("writing the archive's %s: %w", document.name, err)
		}
		if err := writeArchiveEntry(out, document.name, content); err != nil {
			return err
		}
	}
	for _, link := range a.Links {
		if link.Content != "" {
			if err := writeArchiveEntry(out, ArchivePagesDir+link.UUID.String()+ArchiveNoteEnding, []byte(link.Content)); err != nil {
				return err
			}
		}
	}
	for _, note := range a.Notes {
		if err := writeArchiveEntry(out, ArchiveNotesDir+note.UUID.String()+ArchiveNoteEnding, []byte(note.Content)); err != nil {
			return err
		}
	}
	for _, icon := range a.SiteIcons {
		if err := writeArchiveEntry(out, ArchiveSiteIconsDir+icon.Site+"."+icon.Extension, icon.Data); err != nil {
			return err
		}
	}
	for _, snippet := range a.Snippets {
		if err := writeArchiveEntry(out, ArchiveSnippetsDir+snippet.Name, snippet.Data); err != nil {
			return err
		}
	}
	for _, kind := range []struct {
		dir     string
		folders []ArchiveFolder
	}{{ArchiveThemesDir, a.Themes}, {ArchiveIconPacksDir, a.IconPacks}} {
		for _, folder := range kind.folders {
			for _, file := range folder.Files {
				if err := writeArchiveEntry(out, kind.dir+folder.Name+"/"+file.Name, file.Data); err != nil {
					return err
				}
			}
		}
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("closing the archive: %w", err)
	}
	return nil
}

// orEmpty returns the list, or an empty one where it is nil, so that a kind with nothing is written as [].
func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

// writeArchiveEntry writes one file into the archive.
func writeArchiveEntry(out *zip.Writer, name string, content []byte) error {
	entry, err := out.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Unix(0, 0).UTC()})
	if err != nil {
		return fmt.Errorf("writing the archive's %s: %w", name, err)
	}
	if _, err := entry.Write(content); err != nil {
		return fmt.Errorf("writing the archive's %s: %w", name, err)
	}
	return nil
}

// Validate checks every record of the archive as the forms check what a user writes — lengths, the fixed
// lists, a colour, an icon — and the archive as a whole: every UUID stands once among its kind, every
// reference names an object the archive holds, and the catalogs are a tree of five levels. It fails with
// ErrArchive on the first thing that is not so, and names it. The files of a look are checked by their
// own readers, where they are installed.
func (a *Archive) Validate() error {
	if a.Manifest.Format < 1 || a.Manifest.Format > ArchiveFormat {
		return archiveRefusal("its format, %d, is not one this Linkwy reads", a.Manifest.Format)
	}
	if !a.Manifest.Edition.IsValid() || utf8.RuneCountInString(a.Manifest.AppVersion) > archiveVersionMx {
		return archiveRefusal("its manifest names no edition or version of Linkwy")
	}
	for kind, count := range map[string]int{"links": len(a.Links), "notes": len(a.Notes), "catalogs": len(a.Catalogs), "tags": len(a.Tags),
		"rules": len(a.Rules), "workpods": len(a.Workpods), "workspaces": len(a.Workspaces), "pins": len(a.Pins)} {
		if count > ArchiveMaxObjects {
			return archiveRefusal("it holds %d %s, and the most is %d", count, kind, ArchiveMaxObjects)
		}
	}
	check := &archiveCheck{
		documents: map[uuid.UUID]bool{}, links: map[uuid.UUID]bool{}, notes: map[uuid.UUID]bool{},
		catalogs: map[uuid.UUID]bool{}, tags: map[uuid.UUID]bool{}, workpods: map[uuid.UUID]bool{}, workspaces: map[uuid.UUID]bool{},
	}
	steps := []func(*Archive) error{
		check.readTags, check.readCatalogs, check.readLinks, check.readNotes, check.readRules,
		check.readWorkpods, check.readWorkspaces, check.readPins, checkArchiveSettings, checkArchiveIcons,
	}
	for _, step := range steps {
		if err := step(a); err != nil {
			return err
		}
	}
	return nil
}

// archiveRefusal returns a refusal that says what is wrong.
func archiveRefusal(format string, values ...any) error {
	return fmt.Errorf("%w: %s", ErrArchive, fmt.Sprintf(format, values...))
}

// archiveCheck holds the UUIDs an archive's records were read under, for the references that follow.
type archiveCheck struct {
	documents  map[uuid.UUID]bool // links, notes and headers share one table, and so one set of UUIDs
	links      map[uuid.UUID]bool
	notes      map[uuid.UUID]bool
	catalogs   map[uuid.UUID]bool
	tags       map[uuid.UUID]bool
	workpods   map[uuid.UUID]bool
	workspaces map[uuid.UUID]bool
}

// once records a UUID among its kind, and fails on none and on one that stands twice.
func once(seen map[uuid.UUID]bool, id uuid.UUID, kind string) error {
	if id == uuid.Nil {
		return archiveRefusal("a %s has no UUID", kind)
	}
	if seen[id] {
		return archiveRefusal("the %s %s stands twice", kind, id)
	}
	seen[id] = true
	return nil
}

// fits reports whether text holds no more than max characters.
func fits(text string, limit int) bool {
	return utf8.ValidString(text) && utf8.RuneCountInString(text) <= limit
}

// checkLook fails on a colour that is none of the thirteen — none at all is allowed where optional says
// so — and on an icon that is neither a drawing's name nor one emoji.
func checkLook(kind string, id uuid.UUID, color Color, icon string, optional bool) error {
	if !color.IsValid() && (color != "" || !optional) {
		return archiveRefusal("the %s %s has a colour, %q, that is none of Linkwy's", kind, id, color)
	}
	if (IconParams{Icon: icon}).Validate() != nil {
		return archiveRefusal("the %s %s has an icon that is neither a drawing's name nor one emoji", kind, id)
	}
	return nil
}

// checkDates fails where an object's state and its day of deleting do not agree, or a date is missing.
func checkDates(kind string, id uuid.UUID, created, updated time.Time, deleted bool, deletedAt *time.Time) error {
	if created.IsZero() || updated.IsZero() {
		return archiveRefusal("the %s %s lacks the day it was made or changed", kind, id)
	}
	if deleted != (deletedAt != nil) {
		return archiveRefusal("the %s %s is in the Trash without the day it went there, or has that day and is not", kind, id)
	}
	return nil
}

// checkPlaces fails on a place that is none of the archive's objects of its kind, and on one named twice.
func checkPlaces(kind string, id uuid.UUID, places []ArchivePlace, known map[uuid.UUID]bool, of string) error {
	seen := make(map[uuid.UUID]bool, len(places))
	for _, place := range places {
		if !known[place.UUID] {
			return archiveRefusal("the %s %s is in a %s, %s, the archive does not hold", kind, id, of, place.UUID)
		}
		if seen[place.UUID] {
			return archiveRefusal("the %s %s is in the %s %s twice", kind, id, of, place.UUID)
		}
		seen[place.UUID] = true
	}
	return nil
}

func (c *archiveCheck) readTags(a *Archive) error {
	names := make(map[string]bool, len(a.Tags))
	for _, tag := range a.Tags {
		if err := once(c.tags, tag.UUID, "tag"); err != nil {
			return err
		}
		if strings.TrimSpace(tag.Name) == "" || !fits(tag.Name, tagNameMax) || !fits(tag.Description, tagDescMax) || !tag.Source.IsValid() {
			return archiveRefusal("the tag %s has a name, a description or a source that is not what a tag's may be", tag.UUID)
		}
		folded := strings.ToLower(tag.Name)
		if names[folded] {
			return archiveRefusal("two tags are named %q", tag.Name)
		}
		names[folded] = true
		if err := checkLook("tag", tag.UUID, tag.Color, tag.Icon, false); err != nil {
			return err
		}
		if tag.CreatedAt.IsZero() || tag.UpdatedAt.IsZero() {
			return archiveRefusal("the tag %s lacks the day it was made or changed", tag.UUID)
		}
	}
	return nil
}

func (c *archiveCheck) readCatalogs(a *Archive) error {
	parents := make(map[uuid.UUID]*uuid.UUID, len(a.Catalogs))
	for _, catalog := range a.Catalogs {
		if err := once(c.catalogs, catalog.UUID, "catalog"); err != nil {
			return err
		}
		parents[catalog.UUID] = catalog.Parent
		if strings.TrimSpace(catalog.Name) == "" || !fits(catalog.Name, catalogNameMax) || !catalog.State.IsValid() || !catalog.Source.IsValid() {
			return archiveRefusal("the catalog %s has a name, a state or a source that is not what a catalog's may be", catalog.UUID)
		}
		if err := checkLook("catalog", catalog.UUID, catalog.Color, catalog.Icon, true); err != nil {
			return err
		}
		if err := checkDates("catalog", catalog.UUID, catalog.CreatedAt, catalog.UpdatedAt, catalog.State == CatalogStateDeleted, catalog.DeletedAt); err != nil {
			return err
		}
		if err := checkPlaces("catalog", catalog.UUID, catalog.Tags, c.tags, "tag"); err != nil {
			return err
		}
	}
	for id := range parents {
		if _, err := ArchiveCatalogLevel(parents, id); err != nil {
			return err
		}
	}
	return nil
}

// ArchiveCatalogLevel returns how deep a catalog stands, 0 for a root, by walking up its parents. It fails
// on a parent the archive does not hold, on a catalog that is its own ancestor and on a sixth level.
func ArchiveCatalogLevel(parents map[uuid.UUID]*uuid.UUID, id uuid.UUID) (int, error) {
	level := 0
	for at := id; ; level++ {
		parent, held := parents[at]
		if !held {
			return 0, archiveRefusal("the catalog %s stands under a catalog, %s, the archive does not hold", id, at)
		}
		if parent == nil {
			return level, nil
		}
		if level >= CatalogMaxLevel {
			return 0, archiveRefusal("the catalog %s stands deeper than %d levels, or is its own ancestor", id, CatalogLevels)
		}
		at = *parent
	}
}

func (c *archiveCheck) readLinks(a *Archive) error {
	live := make(map[string]bool, len(a.Links))
	for _, link := range a.Links {
		if err := once(c.documents, link.UUID, "link"); err != nil {
			return err
		}
		c.links[link.UUID] = true
		if len(link.Content) > LinkCopyMax || !utf8.ValidString(link.Content) || (a.Manifest.Format == 1 && link.Content != "") {
			return archiveRefusal("the link %s has a page copy outside its format or byte limit", link.UUID)
		}
		if address, err := NormalizeAddress(link.URL); err != nil || address != link.URL {
			return archiveRefusal("the link %s has an address that is no web address in order", link.UUID)
		}
		if !fits(link.Title, LinkTitleMax) || !fits(link.Heading, headingMax) || !fits(link.Description, LinkDescriptionMax) || !link.State.IsValid() || !link.Source.IsValid() {
			return archiveRefusal("the link %s has words, a state or a source that are not what a link's may be", link.UUID)
		}
		deleted := link.State == DocumentStateDeleted
		if err := checkDates("link", link.UUID, link.CreatedAt, link.UpdatedAt, deleted, link.DeletedAt); err != nil {
			return err
		}
		if !deleted {
			if live[link.URL] {
				return archiveRefusal("two links outside the Trash have the address of the link %s", link.UUID)
			}
			live[link.URL] = true
		}
		if err := checkPlaces("link", link.UUID, link.Catalogs, c.catalogs, "catalog"); err != nil {
			return err
		}
		if err := checkPlaces("link", link.UUID, link.Tags, c.tags, "tag"); err != nil {
			return err
		}
	}
	return nil
}

func (c *archiveCheck) readNotes(a *Archive) error {
	for _, note := range a.Notes {
		if err := once(c.documents, note.UUID, "note"); err != nil {
			return err
		}
		c.notes[note.UUID] = true
		if !fits(note.Title, LinkTitleMax) || !fits(note.Content, NoteContentMax) || !note.Source.IsValid() ||
			(note.State != DocumentStateActive && note.State != DocumentStateDeleted) {
			return archiveRefusal("the note %s has a title, a text, a state or a source that are not what a note's may be", note.UUID)
		}
		if err := checkDates("note", note.UUID, note.CreatedAt, note.UpdatedAt, note.State == DocumentStateDeleted, note.DeletedAt); err != nil {
			return err
		}
		if err := checkPlaces("note", note.UUID, note.Catalogs, c.catalogs, "catalog"); err != nil {
			return err
		}
		if err := checkPlaces("note", note.UUID, note.Tags, c.tags, "tag"); err != nil {
			return err
		}
	}
	return nil
}

func (c *archiveCheck) readRules(a *Archive) error {
	seen := make(map[uuid.UUID]bool, len(a.Rules))
	for _, rule := range a.Rules {
		if err := once(seen, rule.UUID, "rule"); err != nil {
			return err
		}
		targets := c.catalogs
		if rule.Type == RuleTypeTag {
			targets = c.tags
		}
		if !rule.Type.IsValid() || !rule.MatchType.IsValid() || !targets[rule.Target] {
			return archiveRefusal("the rule %s has a kind that is none, or files into a %s the archive does not hold", rule.UUID, rule.Type)
		}
		if _, err := ValidatePattern(rule.Pattern); err != nil || !fits(rule.Pattern, rulePatternMax) {
			return archiveRefusal("the rule %s has a pattern that is none", rule.UUID)
		}
		if rule.CreatedAt.IsZero() || rule.UpdatedAt.IsZero() {
			return archiveRefusal("the rule %s lacks the day it was made or changed", rule.UUID)
		}
	}
	return nil
}

func (c *archiveCheck) readWorkpods(a *Archive) error {
	for _, workpod := range a.Workpods {
		if err := once(c.workpods, workpod.UUID, "workpod"); err != nil {
			return err
		}
		if !fits(workpod.Name, objectNameMax) || !workpod.State.IsValid() || !workpod.Source.IsValid() {
			return archiveRefusal("the workpod %s has a name, a state or a source that is not what a workpod's may be", workpod.UUID)
		}
		if err := checkLook("workpod", workpod.UUID, workpod.Color, workpod.Icon, true); err != nil {
			return err
		}
		if err := checkDates("workpod", workpod.UUID, workpod.CreatedAt, workpod.UpdatedAt, workpod.State == WorkpodStateDeleted, workpod.DeletedAt); err != nil {
			return err
		}
		if err := checkPlaces("workpod", workpod.UUID, workpod.Tags, c.tags, "tag"); err != nil {
			return err
		}
		for _, line := range workpod.Lines {
			switch {
			case (line.Document == nil) == (line.Header == nil):
				return archiveRefusal("a line of the workpod %s is not one of a link, a note and a header", workpod.UUID)
			case line.Document != nil:
				if !c.links[*line.Document] && !c.notes[*line.Document] {
					return archiveRefusal("the workpod %s holds a link or a note, %s, the archive does not", workpod.UUID, *line.Document)
				}
			default:
				header := line.Header
				if err := once(c.documents, header.UUID, "header"); err != nil {
					return err
				}
				if strings.TrimSpace(header.Title) == "" || !fits(header.Title, headingMax) || !fits(header.Description, LinkDescriptionMax) || header.CreatedAt.IsZero() || header.UpdatedAt.IsZero() {
					return archiveRefusal("the header %s has words or days that are not what a header's may be", header.UUID)
				}
			}
		}
	}
	return nil
}

func (c *archiveCheck) readWorkspaces(a *Archive) error {
	for _, workspace := range a.Workspaces {
		if err := once(c.workspaces, workspace.UUID, "workspace"); err != nil {
			return err
		}
		if !fits(workspace.Name, objectNameMax) || !workspace.State.IsValid() || !workspace.Source.IsValid() {
			return archiveRefusal("the workspace %s has a name, a state or a source that is not what a workspace's may be", workspace.UUID)
		}
		if err := checkLook("workspace", workspace.UUID, workspace.Color, workspace.Icon, true); err != nil {
			return err
		}
		if err := checkDates("workspace", workspace.UUID, workspace.CreatedAt, workspace.UpdatedAt, workspace.State == WorkspaceStateDeleted, workspace.DeletedAt); err != nil {
			return err
		}
		cards := make(map[uuid.UUID]bool, len(workspace.Cards))
		for _, card := range workspace.Cards {
			if !c.workpods[card.Workpod] || cards[card.Workpod] {
				return archiveRefusal("the workspace %s shows a workpod, %s, the archive does not hold, or shows it twice", workspace.UUID, card.Workpod)
			}
			cards[card.Workpod] = true
			if !card.Size.IsValid() || !card.Limit.IsValid() || (card.Color != "" && !card.Color.IsValid()) {
				return archiveRefusal("a card of the workspace %s has a width, a limit or a colour that is none", workspace.UUID)
			}
		}
	}
	return nil
}

func (c *archiveCheck) readPins(a *Archive) error {
	kinds := map[PinType]map[uuid.UUID]bool{
		PinTypeLink: c.links, PinTypeNote: c.notes, PinTypeCatalog: c.catalogs, PinTypeWorkspace: c.workspaces, PinTypeWorkpod: c.workpods,
	}
	seen := make(map[uuid.UUID]bool, len(a.Pins))
	pinned := make(map[string]bool, len(a.Pins))
	for _, pin := range a.Pins {
		if err := once(seen, pin.UUID, "pin"); err != nil {
			return err
		}
		if !pin.Type.IsValid() || !pin.Target.IsValid() || !kinds[pin.Type][pin.Object] || pin.CreatedAt.IsZero() {
			return archiveRefusal("the pin %s pins a %s the archive does not hold, or has no day it was made", pin.UUID, pin.Type)
		}
		key := string(pin.Type) + "\x00" + string(pin.Target) + "\x00" + pin.Object.String()
		if pinned[key] {
			return archiveRefusal("the %s %s is pinned twice", pin.Type, pin.Object)
		}
		pinned[key] = true
	}
	return nil
}

// checkArchiveSettings fails on a choice of the appearance that is not what a form would take.
func checkArchiveSettings(a *Archive) error {
	kinds := make(map[PinType]bool, len(a.Settings.Dashboard))
	for _, group := range a.Settings.Dashboard {
		if !group.Kind.IsValid() || kinds[group.Kind] {
			return archiveRefusal("its Dashboard names a group that is none, or one twice")
		}
		kinds[group.Kind] = true
	}
	if len(kinds) != 0 && len(kinds) != len(PinTypes) {
		return archiveRefusal("its Dashboard names some of its groups and not all")
	}
	look := a.Settings.Appearance
	if look.Mode != "" && !look.Mode.IsValid() {
		return archiveRefusal("its appearance names a mode, %q, that is none", look.Mode)
	}
	if err := (AppearanceParams{AccentColor: look.AccentColor, FontInterface: look.FontInterface, FontText: look.FontText, FontMonospace: look.FontMonospace, FontSize: look.FontSize}).Validate(); err != nil {
		return archiveRefusal("its appearance: %s", err)
	}
	if err := (NoteDisplay{Width: look.NoteWidth, Spacing: look.NoteSpacing, Headings: look.NoteHeadings, Code: look.NoteCode}).Validate(); err != nil {
		return archiveRefusal("its note display: %s", err)
	}
	names := append([]string{look.Theme, look.IconPack}, look.Snippets...)
	if len(look.Snippets) > AppearanceSnippetsMax {
		return archiveRefusal("its appearance switches on more than %d snippets", AppearanceSnippetsMax)
	}
	for _, name := range names {
		if len(name) > AppearanceNameMax || strings.ContainsAny(name, "/\\\x00") || strings.HasPrefix(name, ".") {
			return archiveRefusal("its appearance names a theme, a snippet or an icon pack that is no plain name")
		}
	}
	if slices.ContainsFunc(look.Snippets, func(name string) bool {
		return !strings.HasSuffix(name, ArchiveSnippetEnding) || name == ArchiveSnippetEnding
	}) {
		return archiveRefusal("its appearance switches on a snippet that is no .css file")
	}
	return nil
}

// checkArchiveIcons fails on an icon whose site or ending is not what an archive carries, on an empty one
// and on two for one site.
func checkArchiveIcons(a *Archive) error {
	sites := make(map[string]bool, len(a.SiteIcons))
	for _, icon := range a.SiteIcons {
		if !ArchiveSiteFits(icon.Site) || !slices.Contains(ArchiveIconEndings, icon.Extension) || len(icon.Data) == 0 || sites[icon.Site] {
			return archiveRefusal("the icon of the site %q is not one an archive carries, or stands twice", icon.Site)
		}
		sites[icon.Site] = true
	}
	return nil
}
