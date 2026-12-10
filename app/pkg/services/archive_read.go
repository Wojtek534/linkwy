package services

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// ErrArchiveNewer reports an archive written in a format newer than this program reads.
var ErrArchiveNewer = errors.New("the archive was written by a newer Linkwy than this one: update Linkwy, then import it")

// ArchiveLimits bounds what ReadArchive takes from one archive.
type ArchiveLimits struct {
	// Packed is the most bytes the archive itself may hold.
	Packed int64
	// Entries is the most entries it may list.
	Entries int
	// Unpacked is the most bytes its files may hold together once unpacked: what the program holds of it.
	Unpacked int64
	// Ratio is the most its files may grow against the archive's own size: a bomb's sign.
	Ratio int64
	// JSON is the most one of its JSON files may hold.
	JSON int64
	// Note is the most one note's file may hold.
	Note int64
	// Icon is the most one site's icon may hold.
	Icon int64
}

const (
	archiveEntries  = 500_000
	archiveUnpacked = 512 << 20
	archiveRatio    = 100
	archiveJSON     = 64 << 20
	// A note holds 50,000 characters, each four bytes at most.
	archiveNote = domain.NoteContentMax * utf8.UTFMax
)

// NewArchiveLimits returns the limits of an archive of at most packed bytes — the import's cap: 500,000
// entries, 512 MB unpacked, 100 to 1, 64 MB a JSON file, a note the schema's 50,000 characters, an icon
// what is kept of one, 512 KB.
func NewArchiveLimits(packed int64) ArchiveLimits {
	return ArchiveLimits{Packed: packed, Entries: archiveEntries, Unpacked: archiveUnpacked, Ratio: archiveRatio, JSON: archiveJSON, Note: archiveNote, Icon: siteIconMax}
}

// IsArchive reports whether a file is a .zip with a manifest at its top: what a Linkwy archive is, and
// nothing else an import reads. It reads the .zip's list alone, and says nothing of whether the archive
// is whole: ReadArchive does.
func IsArchive(file io.ReaderAt, size int64) bool {
	archive, err := zip.NewReader(file, size)
	if archive == nil || (err != nil && !errors.Is(err, zip.ErrInsecurePath)) {
		return false
	}
	return slices.ContainsFunc(archive.File, func(entry *zip.File) bool { return entry.Name == domain.ArchiveManifestFile })
}

// ReadArchive reads a Linkwy archive whole and checks it to its end, and writes nothing: what it returns
// is an archive every record and reference of which passed domain.Archive.Validate. It counts as it reads
// — entries, the bytes unpacked, their ratio to the packed size, each file against the most its kind may
// hold — and refuses, with domain.ErrArchive, a name that is none an archive carries, a link, a device, a
// climbing path, two entries of one name, a JSON file with a field its shape lacks or anything after its
// value, a note with no file or a file with no note, and counts that are not the manifest's. A format
// newer than this program's is refused with ErrArchiveNewer; an older one is read.
func ReadArchive(file io.ReaderAt, size int64, limits ArchiveLimits) (*domain.Archive, error) {
	if size <= 0 || size > limits.Packed {
		return nil, fmt.Errorf("%w: it holds %d bytes, and the most is %d", domain.ErrArchive, size, limits.Packed)
	}
	packed, err := zip.NewReader(file, size)
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) { // every name is checked below, by stricter rules
		return nil, fmt.Errorf("%w: it cannot be read as a .zip: %w", domain.ErrArchive, err)
	}
	if len(packed.File) > limits.Entries {
		return nil, fmt.Errorf("%w: it lists %d entries, and the most is %d", domain.ErrArchive, len(packed.File), limits.Entries)
	}
	reader := &archiveReader{
		limits: limits, budget: min(limits.Unpacked, size*limits.Ratio),
		archive: &domain.Archive{}, seen: map[string]bool{}, documents: map[string]bool{},
		pages: map[uuid.UUID]string{}, notes: map[uuid.UUID]string{}, themes: map[string]*domain.ArchiveFolder{}, packs: map[string]*domain.ArchiveFolder{},
	}
	if err := reader.readFormat(packed); err != nil {
		return nil, err
	}
	for _, entry := range packed.File {
		if err := reader.read(entry); err != nil {
			return nil, err
		}
	}
	return reader.finish()
}

// archiveReader is one reading of an archive: what is left of its budget, and what was read so far.
type archiveReader struct {
	limits    ArchiveLimits
	budget    int64
	archive   *domain.Archive
	seen      map[string]bool // every entry's name, in lower case
	documents map[string]bool // the JSON files read
	format    int
	pages     map[uuid.UUID]string
	notes     map[uuid.UUID]string
	themes    map[string]*domain.ArchiveFolder
	packs     map[string]*domain.ArchiveFolder
}

// refused returns a refusal of the archive that says what is wrong.
func refused(format string, values ...any) error {
	return fmt.Errorf("%w: %s", domain.ErrArchive, fmt.Sprintf(format, values...))
}

// readFormat reads the manifest's format before anything else is read by its shape: an archive of a newer
// format is told apart from a broken one, whatever else its files hold.
func (r *archiveReader) readFormat(packed *zip.Reader) error {
	for _, entry := range packed.File {
		if entry.Name != domain.ArchiveManifestFile {
			continue
		}
		content, err := readZipFile(entry, min(r.limits.JSON, r.budget))
		if err != nil {
			return refused("its manifest cannot be unpacked within what its kind may hold")
		}
		var manifest struct {
			Format int `json:"format"`
		}
		if err := json.Unmarshal(content, &manifest); err != nil || manifest.Format < 1 {
			return refused("its manifest names no format")
		}
		if manifest.Format > domain.ArchiveFormat {
			return ErrArchiveNewer
		}
		r.format = manifest.Format
		return nil
	}
	return refused("it has no manifest: it is no Linkwy archive")
}

// read reads one entry into the archive, by what its name says it is.
func (r *archiveReader) read(entry *zip.File) error {
	name := entry.Name
	if !utf8.ValidString(name) || strings.ContainsAny(name, "\\\x00") || strings.HasPrefix(name, "/") {
		return refused("the name %q is no plain path", name)
	}
	parts := strings.Split(strings.TrimSuffix(name, "/"), "/")
	if slices.ContainsFunc(parts, func(part string) bool { return part == "" || part == "." || part == ".." }) {
		return refused("the name %q climbs out of the archive or names nothing", name)
	}
	folded := strings.ToLower(name)
	if r.seen[folded] {
		return refused("it holds two entries named %q", name)
	}
	r.seen[folded] = true
	mode := entry.Mode()
	if mode.IsDir() || strings.HasSuffix(name, "/") {
		return r.folder(parts, name)
	}
	if mode&fs.ModeType != 0 {
		return refused("%q is a link or a device, not a file", name)
	}
	switch {
	case len(parts) == 1:
		return r.document(entry)
	case len(parts) == 2 && parts[0]+"/" == domain.ArchivePagesDir:
		return r.page(entry, parts[1])
	case len(parts) == 2 && parts[0]+"/" == domain.ArchiveNotesDir:
		return r.note(entry, parts[1])
	case len(parts) == 2 && parts[0]+"/" == domain.ArchiveSiteIconsDir:
		return r.icon(entry, parts[1])
	case len(parts) == 2 && parts[0]+"/" == domain.ArchiveSnippetsDir:
		return r.snippet(entry, parts[1])
	case len(parts) == 3 && parts[0]+"/" == domain.ArchiveThemesDir:
		return r.lookFile(entry, r.themes, parts[1], parts[2], domain.AppearanceThemesMax)
	case len(parts) == 3 && parts[0]+"/" == domain.ArchiveIconPacksDir:
		return r.lookFile(entry, r.packs, parts[1], parts[2], domain.AppearancePacksMax)
	default:
		return refused("%q is nothing an archive carries", name)
	}
}

// folder lets through a folder's own entry where the archive has such a folder, and holds nothing of it.
func (r *archiveReader) folder(parts []string, name string) error {
	top := parts[0] + "/"
	plain := []string{domain.ArchiveNotesDir, domain.ArchiveSiteIconsDir, domain.ArchiveSnippetsDir}
	named := []string{domain.ArchiveThemesDir, domain.ArchiveIconPacksDir}
	if r.format >= 2 {
		plain = append(plain, domain.ArchivePagesDir)
	}
	switch {
	case len(parts) == 1 && (slices.Contains(plain, top) || slices.Contains(named, top)):
		return nil
	case len(parts) == 2 && slices.Contains(named, top) && CheckAppearanceName(parts[1]) == nil:
		return nil
	default:
		return refused("the folder %q is none an archive carries", name)
	}
}

// content unpacks one entry, of at most limit bytes, and takes it off the budget.
func (r *archiveReader) content(entry *zip.File, limit int64) ([]byte, error) {
	if entry.UncompressedSize64 > uint64(max(limit, 0)) {
		return nil, refused("%q holds more than its kind may: %d bytes at most", entry.Name, limit)
	}
	content, err := readZipFile(entry, min(limit, r.budget))
	if err != nil {
		return nil, refused("%q cannot be unpacked within what its kind and the archive may hold", entry.Name)
	}
	r.budget -= int64(len(content))
	return content, nil
}

// document reads one of the archive's JSON files into its place, strictly.
func (r *archiveReader) document(entry *zip.File) error {
	targets := map[string]any{
		domain.ArchiveManifestFile: &r.archive.Manifest, domain.ArchiveLinksFile: &r.archive.Links, domain.ArchiveNotesFile: &r.archive.Notes,
		domain.ArchiveCatalogsFile: &r.archive.Catalogs, domain.ArchiveTagsFile: &r.archive.Tags, domain.ArchiveRulesFile: &r.archive.Rules,
		domain.ArchiveWorkpodsFile: &r.archive.Workpods, domain.ArchiveWorkspacesFile: &r.archive.Workspaces, domain.ArchivePinsFile: &r.archive.Pins,
		domain.ArchiveSettingsFile: &r.archive.Settings,
	}
	target, known := targets[entry.Name]
	if !known {
		return refused("%q is nothing an archive carries", entry.Name)
	}
	content, err := r.content(entry, r.limits.JSON)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return refused("%s is not what its kind's file holds: %s", entry.Name, err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return refused("%s holds something after its value", entry.Name)
	}
	r.documents[entry.Name] = true
	return nil
}

// note reads a note's Markdown, kept until the notes' own file names the note.
func (r *archiveReader) note(entry *zip.File, file string) error {
	name, isNote := strings.CutSuffix(file, domain.ArchiveNoteEnding)
	id, err := uuid.Parse(name)
	if !isNote || err != nil || id.String() != name {
		return refused("%q is no note's file", entry.Name)
	}
	content, err := r.content(entry, r.limits.Note)
	if err != nil {
		return err
	}
	if !utf8.Valid(content) {
		return refused("the note %s is no text", id)
	}
	r.notes[id] = string(content)
	return nil
}

// icon reads a site's icon: the site and the kind of picture are its file's name.
func (r *archiveReader) icon(entry *zip.File, file string) error {
	at := strings.LastIndex(file, ".")
	if at <= 0 {
		return refused("%q is no site's icon", entry.Name)
	}
	content, err := r.content(entry, r.limits.Icon)
	if err != nil {
		return err
	}
	r.archive.SiteIcons = append(r.archive.SiteIcons, domain.ArchiveIcon{Site: file[:at], Extension: file[at+1:], Data: content})
	return nil
}

// snippet reads one snippet, under a name the appearance's store would write.
func (r *archiveReader) snippet(entry *zip.File, file string) error {
	if CheckAppearanceName(file) != nil || !strings.HasSuffix(file, domain.ArchiveSnippetEnding) {
		return refused("%q is no snippet", entry.Name)
	}
	if len(r.archive.Snippets) >= domain.AppearanceSnippetFilesMax {
		return refused("it holds more than %d snippets", domain.AppearanceSnippetFilesMax)
	}
	content, err := r.content(entry, CSSMaxBytes)
	if err != nil {
		return err
	}
	r.archive.Snippets = append(r.archive.Snippets, domain.ArchiveFile{Name: file, Data: content})
	return nil
}

// lookFile reads one file of a theme or an icon pack into its folder, both under names the appearance's
// store would write. What the file holds is its installer's to check.
func (r *archiveReader) lookFile(entry *zip.File, folders map[string]*domain.ArchiveFolder, folder, file string, most int) error {
	if CheckAppearanceName(folder) != nil || CheckAppearanceName(file) != nil {
		return refused("%q is no file of a theme or an icon pack", entry.Name)
	}
	kept, known := folders[folder]
	if !known {
		if len(folders) >= most {
			return refused("it holds more than %d themes or icon packs", most)
		}
		kept = &domain.ArchiveFolder{Name: folder}
		folders[folder] = kept
	}
	if len(kept.Files) >= AppearanceFolderMax {
		return refused("the folder %q holds more than %d files", folder, AppearanceFolderMax)
	}
	content, err := r.content(entry, AppearanceFileMax)
	if err != nil {
		return err
	}
	kept.Files = append(kept.Files, domain.ArchiveFile{Name: file, Data: content})
	return nil
}

// finish joins what was read into one archive, and checks it as a whole.
func (r *archiveReader) finish() (*domain.Archive, error) {
	archive := r.archive
	for _, name := range []string{
		domain.ArchiveManifestFile, domain.ArchiveLinksFile, domain.ArchiveNotesFile, domain.ArchiveCatalogsFile, domain.ArchiveTagsFile,
		domain.ArchiveRulesFile, domain.ArchiveWorkpodsFile, domain.ArchiveWorkspacesFile, domain.ArchivePinsFile, domain.ArchiveSettingsFile,
	} {
		if !r.documents[name] {
			return nil, refused("it has no %s", name)
		}
	}
	for i := range archive.Links {
		archive.Links[i].Content = r.pages[archive.Links[i].UUID]
		delete(r.pages, archive.Links[i].UUID)
	}
	if len(r.pages) > 0 {
		return nil, refused("it holds %d page files its link list does not name", len(r.pages))
	}
	for i := range archive.Notes {
		content, held := r.notes[archive.Notes[i].UUID]
		if !held {
			return nil, refused("the note %s has no file", archive.Notes[i].UUID)
		}
		archive.Notes[i].Content = content
		delete(r.notes, archive.Notes[i].UUID)
	}
	if len(r.notes) > 0 {
		return nil, refused("it holds %d files of notes its list does not name", len(r.notes))
	}
	archive.Themes, archive.IconPacks = foldersOf(r.themes), foldersOf(r.packs)
	slices.SortFunc(archive.Snippets, func(a, b domain.ArchiveFile) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(archive.SiteIcons, func(a, b domain.ArchiveIcon) int { return strings.Compare(a.Site, b.Site) })
	if archive.Counts() != archive.Manifest.Counts {
		return nil, refused("it does not hold what its manifest counts")
	}
	if err := archive.Validate(); err != nil {
		return nil, err
	}
	return archive, nil
}

// foldersOf returns the folders by name, each with its files by name.
func foldersOf(folders map[string]*domain.ArchiveFolder) []domain.ArchiveFolder {
	list := make([]domain.ArchiveFolder, 0, len(folders))
	for _, folder := range folders {
		slices.SortFunc(folder.Files, func(a, b domain.ArchiveFile) int { return strings.Compare(a.Name, b.Name) })
		list = append(list, *folder)
	}
	slices.SortFunc(list, func(a, b domain.ArchiveFolder) int { return strings.Compare(a.Name, b.Name) })
	return list
}

// page reads format 2's optional UTF-8 copy, under its byte limit before allocating the body.
func (r *archiveReader) page(entry *zip.File, file string) error {
	if r.format < 2 {
		return refused("a format 1 archive cannot carry pages")
	}
	name, isPage := strings.CutSuffix(file, domain.ArchiveNoteEnding)
	id, err := uuid.Parse(name)
	if !isPage || err != nil || id == uuid.Nil || id.String() != name {
		return refused("%q is no page's file", entry.Name)
	}
	content, err := r.content(entry, domain.LinkCopyMax)
	if err != nil {
		return err
	}
	if !utf8.Valid(content) {
		return refused("the page %s is no UTF-8 text", id)
	}
	r.pages[id] = string(content)
	return nil
}
