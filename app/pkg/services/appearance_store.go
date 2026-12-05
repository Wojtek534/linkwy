package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// AppearanceKind is one of the three folders of the data folder a look is kept in.
type AppearanceKind string

// The folders of the data folder a look is kept in.
const (
	// AppearanceThemes holds a folder a theme: its manifest.json, its theme.css and the files they use.
	AppearanceThemes AppearanceKind = "themes"
	// AppearanceSnippets holds a file a snippet, {name}.css.
	AppearanceSnippets AppearanceKind = "snippets"
	// AppearanceIcons holds a folder an icon pack: its manifest.json and its drawings.
	AppearanceIcons AppearanceKind = "icons"
)

const (
	// ThemeStylesheet is the file a theme's rules stand in.
	ThemeStylesheet = "theme.css"
	// ThemeManifest is the file that says what a theme or an icon pack is: its name, its version, its author.
	ThemeManifest = "manifest.json"
	// ManifestMaxBytes is the most a manifest may hold.
	ManifestMaxBytes = 64 << 10
	// AppearanceFileMax is the most any one file of a theme or a pack may hold: an install's whole budget.
	AppearanceFileMax = 5 << 20
	// AppearanceFolderMax is the most files a theme or a pack may hold.
	AppearanceFolderMax = 200

	usersDir        = "users"
	appearancePerm  = 0o700
	appearanceFile  = 0o600
	temporarySuffix = ".part"
	manifestURLMax  = 500
)

// The refusals of the store, each of which a handler answers as not found or as a field's error.
var (
	// ErrAppearanceName says a name is none a theme, a snippet, a pack or one of their files may carry.
	ErrAppearanceName = errors.New("the name may hold letters, digits, spaces, dots, underscores and hyphens, 150 bytes at most, and may not start with a dot")
	// ErrAppearanceReadOnly says the files asked to change are the program's own.
	ErrAppearanceReadOnly = errors.New("a theme the program ships cannot be changed")
	// ErrAppearanceTooLarge says a file holds more than its limit.
	ErrAppearanceTooLarge = errors.New("the file holds more than is allowed")
	// ErrManifest says a manifest is not what a theme's or a pack's must be.
	ErrManifest = errors.New("the manifest is refused")
	// ErrAppearanceContent says a file holds something other than its ending says.
	ErrAppearanceContent = errors.New("the file is not what its ending says")
	// ErrAppearanceFull says a folder keeps as many themes, packs or snippets as it may.
	ErrAppearanceFull = errors.New("no more can be kept: remove one first")
)

// The types of the two kinds of file the program looks into before it serves them.
const (
	// ContentTypeCSS is a stylesheet's type, which is scanned as it is served.
	ContentTypeCSS = "text/css; charset=utf-8"
	// ContentTypeSVG is a drawing's type, which is served under a policy that lets it run nothing.
	ContentTypeSVG = "image/svg+xml"
)

// appearanceTypes names the type of every kind of file a theme may hold and the program serves, by its
// ending. A kind that is not here is neither installed nor served, whatever an archive or a folder holds:
// no page and no script among them.
var appearanceTypes = map[string]string{
	".css":   ContentTypeCSS,
	".woff2": "font/woff2",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".webp":  "image/webp",
	".gif":   "image/gif",
	".svg":   ContentTypeSVG,
}

// AppearanceContentType returns the type a file of a theme is served under, by its name's ending, and
// whether the program serves — and so installs — a file of that kind at all. A theme's manifest is no such
// file: it is read, never served.
func AppearanceContentType(file string) (string, bool) {
	contentType, known := appearanceTypes[strings.ToLower(path.Ext(file))]
	return contentType, known
}

// appearanceMarks are the bytes a font or a picture of a theme opens on, by its ending. A stylesheet has
// none — the scanner reads it — and a drawing is read by the cleaner.
var appearanceMarks = map[string][]string{
	".woff2": {"wOF2"},
	".png":   {"\x89PNG\r\n\x1a\n"},
	".jpg":   {"\xff\xd8\xff"},
	".gif":   {"GIF87a", "GIF89a"},
}

const (
	webpEnding = ".webp"
	webpOpens  = "RIFF"
	webpNamed  = "WEBP" // after the four bytes of its length
	webpHead   = 12
)

// CheckAppearanceContent reports why a file of a theme may not be kept under its name: its ending is none
// the program serves, or its bytes are not what the ending says — a font or a picture by the bytes its kind
// opens on, a drawing by the cleaner reading it as one. A stylesheet passes here and is the scanner's. So a
// page or a script named as a picture is never kept, whatever a browser would have made of it.
func CheckAppearanceContent(file string, content []byte) error {
	ending := strings.ToLower(path.Ext(file))
	contentType, known := appearanceTypes[ending]
	switch {
	case !known:
		return fmt.Errorf("%w: %s is of no kind a theme may hold", ErrAppearanceContent, file)
	case contentType == ContentTypeCSS:
		return nil
	case contentType == ContentTypeSVG:
		if _, err := CleanSVG(content, ""); err != nil {
			return fmt.Errorf("%w: %s: %w", ErrAppearanceContent, file, err)
		}
		return nil
	case ending == webpEnding:
		if len(content) >= webpHead && string(content[:len(webpOpens)]) == webpOpens && string(content[webpHead-len(webpNamed):webpHead]) == webpNamed {
			return nil
		}
	default:
		for _, mark := range appearanceMarks[ending] {
			if strings.HasPrefix(string(content[:min(len(content), len(mark))]), mark) {
				return nil
			}
		}
	}
	return fmt.Errorf("%w: %s", ErrAppearanceContent, file)
}

// Room reports ErrAppearanceFull where a kind's folder in a scope already keeps the most it may: its themes
// or its packs by their folders, its snippets by their files.
func (s *AppearanceStore) Room(scope AppearanceScope, kind AppearanceKind) error {
	limit := map[AppearanceKind]int{
		AppearanceThemes:   domain.AppearanceThemesMax,
		AppearanceIcons:    domain.AppearancePacksMax,
		AppearanceSnippets: domain.AppearanceSnippetFilesMax,
	}[kind]
	entries, err := s.List(scope, kind)
	if err != nil {
		return err
	}
	kept := 0
	for _, entry := range entries {
		if entry.Folder == (kind != AppearanceSnippets) {
			kept++
		}
	}
	if kept >= limit {
		return fmt.Errorf("%w: this folder keeps %d %s at most", ErrAppearanceFull, limit, kind)
	}
	return nil
}

// reservedNames are the file names Windows keeps for its devices, whatever follows their dot.
var reservedNames = []string{
	"con", "prn", "aux", "nul",
	"com1", "com2", "com3", "com4", "com5", "com6", "com7", "com8", "com9",
	"lpt1", "lpt2", "lpt3", "lpt4", "lpt5", "lpt6", "lpt7", "lpt8", "lpt9",
}

// CheckAppearanceName reports why name may not be the name of a theme, a snippet, an icon pack or a file of
// one: it is letters, digits, spaces, dots, underscores and hyphens alone, 150 bytes at most, with no dot
// at its start and neither a dot nor a space at its end, and none of the names Windows keeps for itself.
// Such a name is one path element on every system, so it can name nothing outside its folder.
func CheckAppearanceName(name string) error {
	if name == "" || len(name) > domain.AppearanceNameMax || !utf8.ValidString(name) {
		return ErrAppearanceName
	}
	if strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".") || strings.TrimSpace(name) != name {
		return ErrAppearanceName
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.Mn, r) && !strings.ContainsRune(" ._-", r) {
			return ErrAppearanceName
		}
	}
	stem, _, _ := strings.Cut(name, ".")
	if slices.Contains(reservedNames, strings.ToLower(strings.TrimSpace(stem))) {
		return ErrAppearanceName
	}
	return nil
}

// AppearanceScope says whose files are meant: the program's own, the installation's, or one user's.
type AppearanceScope struct {
	tier string    // tierShipped, tierShared or tierOwn
	user uuid.UUID // the user, on tierOwn
}

const (
	tierShipped = "shipped"
	tierShared  = "shared"
	tierOwn     = "own"
)

// Shipped reports whether the scope is the program's own files, which nothing changes.
func (s AppearanceScope) Shipped() bool {
	return s.tier == tierShipped
}

// Shared reports whether the scope is the installation's files, which every user of it sees.
func (s AppearanceScope) Shared() bool {
	return s.tier == tierShared
}

// AppearanceEntry is one thing of a folder: a theme, a snippet, an icon pack, or a file of one.
type AppearanceEntry struct {
	// Name is the entry's name, which passed CheckAppearanceName.
	Name string
	// Folder says the entry is a folder: a theme or a pack.
	Folder bool
	// Size is a file's size in bytes.
	Size int64
	// Changed is when the entry last changed.
	Changed time.Time
}

// Manifest is what a theme's or an icon pack's manifest.json says of it. A theme's is Obsidian's shape; a
// pack's adds its licence.
type Manifest struct {
	Name          string `json:"name"`
	Version       string `json:"version"`
	MinAppVersion string `json:"minAppVersion"`
	Author        string `json:"author"`
	AuthorURL     string `json:"authorUrl"`
	Licence       string `json:"licence"`
}

// AppearanceStore keeps the files a look is made of — themes, snippets and icon packs — in the data folder:
// the installation's in themes/, snippets/ and icons/, and on a server a user's own in the same three under
// users/{uuid}/. On the desktop the one user's own are the installation's. Every file is reached through a
// root opened on its folder, by a name checked first, so no name and no link in a folder leads out of it.
type AppearanceStore struct {
	dataDir      string
	edition      domain.Edition
	shipped      fs.FS  // the themes built into the program, a folder a theme; nil where it ships none
	shippedStamp string // the sum of those files, which never change while the program runs
}

// NewAppearanceStore returns the store on the data folder, with the installation's three folders made
// where they are missing. shipped holds the themes built into the program, or is nil.
func NewAppearanceStore(dataDir string, edition domain.Edition, shipped fs.FS) (*AppearanceStore, error) {
	store := &AppearanceStore{dataDir: dataDir, edition: edition, shipped: shipped}
	for _, kind := range []AppearanceKind{AppearanceThemes, AppearanceSnippets, AppearanceIcons} {
		if err := os.MkdirAll(filepath.Join(dataDir, string(kind)), appearancePerm); err != nil {
			return nil, fmt.Errorf("making the folder %s of the data folder: %w", kind, err)
		}
	}
	if shipped != nil {
		sum := sha256.New()
		err := fs.WalkDir(shipped, ".", func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			content, err := fs.ReadFile(shipped, name)
			if err != nil {
				return err
			}
			_, _ = io.WriteString(sum, name+"\x00") // a hash's writer never fails
			_, _ = sum.Write(content)
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("reading the shipped themes: %w", err)
		}
		store.shippedStamp = hex.EncodeToString(sum.Sum(nil))[:staticTagLen]
	}
	return store, nil
}

// Shipped returns the scope of the themes built into the program.
func (s *AppearanceStore) Shipped() AppearanceScope {
	return AppearanceScope{tier: tierShipped}
}

// Shared returns the scope of the installation's files: what an admin installs for everyone on a server,
// and everything on the desktop.
func (s *AppearanceStore) Shared() AppearanceScope {
	return AppearanceScope{tier: tierShared}
}

// Own returns the scope of one user's own files. On the desktop that is the installation's.
func (s *AppearanceStore) Own(user uuid.UUID) AppearanceScope {
	if s.edition == domain.EditionDesktop {
		return s.Shared()
	}
	return AppearanceScope{tier: tierOwn, user: user}
}

// Scopes returns where a user's look may come from, the nearest first: the user's own files, the
// installation's, and for a theme the program's.
func (s *AppearanceStore) Scopes(user uuid.UUID, kind AppearanceKind) []AppearanceScope {
	scopes := []AppearanceScope{s.Own(user)}
	if s.edition != domain.EditionDesktop && kind != AppearanceSnippets {
		scopes = append(scopes, s.Shared()) // a snippet reaches its own user's pages alone
	}
	if kind == AppearanceThemes && s.shipped != nil {
		scopes = append(scopes, s.Shipped())
	}
	return scopes
}

// Find returns the nearest scope of the user's that holds the theme, the snippet or the pack of that name.
func (s *AppearanceStore) Find(user uuid.UUID, kind AppearanceKind, name string) (AppearanceScope, bool) {
	if CheckAppearanceName(name) != nil {
		return AppearanceScope{}, false
	}
	for _, scope := range s.Scopes(user, kind) {
		if _, err := s.Stamp(scope, kind, name); err == nil {
			return scope, true
		}
	}
	return AppearanceScope{}, false
}

// Dir returns the folder of a kind in a scope, as a path of this computer, for a page that shows where the
// files are. The program's own files stand in no folder.
func (s *AppearanceStore) Dir(scope AppearanceScope, kind AppearanceKind) string {
	switch scope.tier {
	case tierOwn:
		return filepath.Join(s.dataDir, usersDir, scope.user.String(), string(kind))
	case tierShared:
		return filepath.Join(s.dataDir, string(kind))
	default:
		return ""
	}
}

// List returns what a kind's folder holds in a scope, by name: its folders and its files. An entry whose
// name is none the store would write, a link and anything else that is no plain file or folder are left out.
// A folder that is not there yet holds nothing.
func (s *AppearanceStore) List(scope AppearanceScope, kind AppearanceKind, folder ...string) ([]AppearanceEntry, error) {
	if len(folder) > 1 {
		return nil, ErrAppearanceName
	}
	for _, name := range folder {
		if err := CheckAppearanceName(name); err != nil {
			return nil, err
		}
	}
	dir := path.Join(folder...)
	if dir == "" {
		dir = "."
	}
	var listed []fs.DirEntry
	if scope.Shipped() {
		if s.shipped == nil {
			return nil, nil
		}
		var err error
		if listed, err = fs.ReadDir(s.shipped, dir); err != nil {
			return nil, fmt.Errorf("listing the shipped %s: %w", kind, err)
		}
	} else {
		root, err := s.root(scope, kind, false)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		defer root.Close()
		if listed, err = fs.ReadDir(root.FS(), dir); err != nil {
			return nil, fmt.Errorf("listing %s: %w", kind, err)
		}
	}
	entries := make([]AppearanceEntry, 0, len(listed))
	for _, item := range listed {
		if CheckAppearanceName(item.Name()) != nil || (!item.IsDir() && !item.Type().IsRegular()) {
			continue
		}
		info, err := item.Info()
		if err != nil {
			continue // it went between the listing and the look
		}
		entries = append(entries, AppearanceEntry{Name: item.Name(), Folder: item.IsDir(), Size: info.Size(), Changed: info.ModTime()})
	}
	slices.SortFunc(entries, func(a, b AppearanceEntry) int { return strings.Compare(a.Name, b.Name) })
	return entries, nil
}

// ReadFile returns a file of a kind's folder: a snippet by its file's name, a theme's or a pack's file by
// the folder's name and its own. It fails with fs.ErrNotExist on a file that is not there or is no plain
// file, and with ErrAppearanceTooLarge on one that holds more than limit bytes.
func (s *AppearanceStore) ReadFile(scope AppearanceScope, kind AppearanceKind, limit int64, names ...string) ([]byte, time.Time, error) {
	name, err := joinNames(names)
	if err != nil {
		return nil, time.Time{}, err
	}
	var file fs.File
	if scope.Shipped() {
		if s.shipped == nil {
			return nil, time.Time{}, fs.ErrNotExist
		}
		if file, err = s.shipped.Open(name); err != nil {
			return nil, time.Time{}, fmt.Errorf("opening the shipped file %s: %w", name, err)
		}
	} else {
		root, err := s.root(scope, kind, false)
		if err != nil {
			return nil, time.Time{}, err
		}
		defer root.Close()
		// The last element is looked at without following it: a link is no file of the store's, even one
		// that stays inside the folder.
		if info, err := root.Lstat(name); err != nil || !info.Mode().IsRegular() {
			return nil, time.Time{}, fmt.Errorf("the file %s: %w", name, fs.ErrNotExist)
		}
		if file, err = root.Open(name); err != nil {
			return nil, time.Time{}, fmt.Errorf("opening the file %s: %w", name, err)
		}
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, time.Time{}, fmt.Errorf("the file %s: %w", name, fs.ErrNotExist)
	}
	if info.Size() > limit {
		return nil, time.Time{}, fmt.Errorf("the file %s: %w", name, ErrAppearanceTooLarge)
	}
	content, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("reading the file %s: %w", name, err)
	}
	if int64(len(content)) > limit {
		return nil, time.Time{}, fmt.Errorf("the file %s: %w", name, ErrAppearanceTooLarge)
	}
	return content, info.ModTime(), nil
}

// WriteFile keeps a file of a kind's folder, in the place of the one of that name, making the theme's or
// the pack's folder where it is missing. The file is written beside its place and moved into it, so a
// reader sees the old file or the new one and never half of either.
func (s *AppearanceStore) WriteFile(scope AppearanceScope, kind AppearanceKind, content []byte, names ...string) error {
	name, err := joinNames(names)
	if err != nil {
		return err
	}
	if scope.Shipped() {
		return ErrAppearanceReadOnly
	}
	if len(content) > AppearanceFileMax {
		return fmt.Errorf("the file %s: %w", name, ErrAppearanceTooLarge)
	}
	root, err := s.root(scope, kind, true)
	if err != nil {
		return err
	}
	defer root.Close()
	if len(names) == 2 {
		if err := root.Mkdir(names[0], appearancePerm); err != nil && !errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("making the folder %s: %w", names[0], err)
		}
	}
	// A leading dot is a name no caller can ask for and no listing shows.
	part := path.Join(path.Dir(name), "."+path.Base(name)+temporarySuffix)
	file, err := root.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, appearanceFile)
	if err != nil {
		return fmt.Errorf("writing the file %s: %w", name, err)
	}
	_, err = file.Write(content)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = root.Rename(part, name)
	}
	if err != nil {
		_ = root.Remove(part) // what was half written is of no use
		return fmt.Errorf("writing the file %s: %w", name, err)
	}
	return nil
}

// Remove takes away a snippet's file, or a theme's or a pack's folder with everything in it. What is not
// there is no error: it is gone either way.
func (s *AppearanceStore) Remove(scope AppearanceScope, kind AppearanceKind, name string) error {
	if err := CheckAppearanceName(name); err != nil {
		return err
	}
	if scope.Shipped() {
		return ErrAppearanceReadOnly
	}
	root, err := s.root(scope, kind, false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.RemoveAll(name); err != nil {
		return fmt.Errorf("removing %s: %w", name, err)
	}
	return nil
}

// Stamp returns a short word that changes whenever a snippet's file, or any file of a theme's or a pack's
// folder, changes: the newest change among them and how many they are. It fails with fs.ErrNotExist where
// there is no such file or folder.
func (s *AppearanceStore) Stamp(scope AppearanceScope, kind AppearanceKind, name string) (string, error) {
	if err := CheckAppearanceName(name); err != nil {
		return "", err
	}
	if scope.Shipped() {
		if s.shipped == nil {
			return "", fs.ErrNotExist
		}
		if _, err := fs.Stat(s.shipped, name); err != nil {
			return "", fmt.Errorf("the shipped %s: %w", name, err)
		}
		return s.shippedStamp, nil
	}
	root, err := s.root(scope, kind, false)
	if err != nil {
		return "", err
	}
	defer root.Close()
	info, err := root.Lstat(name)
	if err != nil {
		return "", fmt.Errorf("looking at %s: %w", name, err)
	}
	switch {
	case info.Mode().IsRegular():
		return stampOf(info.ModTime(), 1), nil
	case !info.IsDir():
		return "", fmt.Errorf("%s is neither a file nor a folder: %w", name, fs.ErrNotExist)
	}
	files, err := fs.ReadDir(root.FS(), name)
	if err != nil {
		return "", fmt.Errorf("listing %s: %w", name, err)
	}
	newest := info.ModTime()
	for _, file := range files {
		if changed, err := file.Info(); err == nil && changed.ModTime().After(newest) {
			newest = changed.ModTime()
		}
	}
	return stampOf(newest, len(files)), nil
}

// ReadManifest returns what the manifest of a theme or an icon pack says, and fails with ErrManifest on one
// that is too large, is no JSON object, names another thing than its folder, or holds a value that is none
// a page may print.
func (s *AppearanceStore) ReadManifest(scope AppearanceScope, kind AppearanceKind, name string) (Manifest, error) {
	content, _, err := s.ReadFile(scope, kind, ManifestMaxBytes, name, ThemeManifest)
	if errors.Is(err, ErrAppearanceTooLarge) {
		return Manifest{}, fmt.Errorf("%w: it holds more than %d KB", ErrManifest, ManifestMaxBytes>>10)
	}
	if err != nil {
		return Manifest{}, err
	}
	return ParseManifest(content, name)
}

// ParseManifest reads a manifest's bytes as the manifest of the thing its folder names: every check of
// InstallManifest's, and the name must be the folder's.
func ParseManifest(content []byte, folder string) (Manifest, error) {
	manifest, err := parseManifest(content)
	if err != nil {
		return Manifest{}, err
	}
	if manifest.Name != folder {
		return Manifest{}, fmt.Errorf("%w: its name %q is not its folder's, %q", ErrManifest, manifest.Name, folder)
	}
	return manifest, nil
}

// InstallManifest returns the checked manifest of an archive that is being installed, from the files
// ReadZip handed on: the archive's own folder is gone by then, so the manifest's name — checked as the
// store checks any name — is what the theme or the pack is installed as. It fails with ErrManifest where
// the archive holds no manifest.json, or one that is not what a manifest must be.
func InstallManifest(entries []ZipEntry) (Manifest, error) {
	for _, entry := range entries {
		if entry.Name == ThemeManifest {
			return parseManifest(entry.Data)
		}
	}
	return Manifest{}, fmt.Errorf("%w: the archive holds no %s", ErrManifest, ThemeManifest)
}

// parseManifest reads a manifest's bytes and checks every value a page may print or a folder be named by.
func parseManifest(content []byte) (Manifest, error) {
	if len(content) > ManifestMaxBytes {
		return Manifest{}, fmt.Errorf("%w: it holds more than %d KB", ErrManifest, ManifestMaxBytes>>10)
	}
	var manifest Manifest
	if err := json.Unmarshal(content, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("%w: it is no JSON object: %w", ErrManifest, err)
	}
	if err := CheckAppearanceName(manifest.Name); err != nil {
		return Manifest{}, fmt.Errorf("%w: its name: %w", ErrManifest, err)
	}
	for field, value := range map[string]string{"version": manifest.Version, "minAppVersion": manifest.MinAppVersion, "author": manifest.Author} {
		if len(value) > domain.AppearanceNameMax || strings.ContainsFunc(value, unicode.IsControl) {
			return Manifest{}, fmt.Errorf("%w: its %s is longer than %d bytes or holds a control character", ErrManifest, field, domain.AppearanceNameMax)
		}
	}
	if len(manifest.Licence) > manifestURLMax || strings.ContainsFunc(manifest.Licence, unicode.IsControl) {
		return Manifest{}, fmt.Errorf("%w: its licence is longer than %d bytes or holds a control character", ErrManifest, manifestURLMax)
	}
	if manifest.AuthorURL != "" {
		address, err := url.Parse(manifest.AuthorURL)
		if err != nil || len(manifest.AuthorURL) > manifestURLMax || (address.Scheme != "https" && address.Scheme != "http") || address.Host == "" {
			return Manifest{}, fmt.Errorf("%w: its authorUrl is no http or https address", ErrManifest)
		}
	}
	return manifest, nil
}

// root opens the folder of a kind in a scope; with create it is made first where it is missing.
func (s *AppearanceStore) root(scope AppearanceScope, kind AppearanceKind, create bool) (*os.Root, error) {
	if scope.tier != tierShared && scope.tier != tierOwn {
		return nil, fmt.Errorf("the scope %q has no folder: %w", scope.tier, fs.ErrNotExist)
	}
	if kind != AppearanceThemes && kind != AppearanceSnippets && kind != AppearanceIcons {
		return nil, fmt.Errorf("%q is no folder of the store: %w", kind, fs.ErrNotExist)
	}
	dir := s.Dir(scope, kind) // built from the data folder, a UUID's own letters and one of three names
	if create {
		if err := os.MkdirAll(dir, appearancePerm); err != nil {
			return nil, fmt.Errorf("making the folder %s: %w", kind, err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("opening the folder %s: %w", kind, err)
	}
	return root, nil
}

// joinNames returns the path of a file inside a kind's folder from one or two checked names.
func joinNames(names []string) (string, error) {
	if len(names) < 1 || len(names) > 2 {
		return "", ErrAppearanceName
	}
	for _, name := range names {
		if err := CheckAppearanceName(name); err != nil {
			return "", err
		}
	}
	return path.Join(names...), nil
}

// stampOf writes a moment and a count as a short word an address can carry.
func stampOf(changed time.Time, files int) string {
	return strconv.FormatInt(changed.UnixNano(), 36) + "-" + strconv.Itoa(files)
}
