package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/funcmap"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

const (
	drawingSuffix   = ".svg"
	drawingPrefix   = "lwp-" // what every id of a pack's drawing opens on, before the sum of its pack and file
	drawingSumLen   = 8
	packKeyBuiltIn  = "" // the key of the set every page for nobody, and every account on Linkwy's own pack, renders with
	packStampJoiner = "\x00"
	keyRequestIcons = "linkwy.icons" // where a request keeps the icons it draws with
	iconSetsMax     = 64             // the most users' icons kept loaded at once
)

// ErrIconPack is what every refusal of an icon pack's install wraps.
var ErrIconPack = errors.New("the icon pack is refused")

// iconPackWrites serializes installs so two uploads cannot replace each other's new pack.
var iconPackWrites sync.Mutex

// IconPack is one installed icon pack: its manifest, where it stands and how many drawings it holds.
type IconPack struct {
	Manifest Manifest
	Scope    AppearanceScope
	Drawings int
}

// IconPacks keeps the icon packs of the data folder and hands each request the icons it draws with: the
// pack its account uses laid over Linkwy's own, and behind them the drawings of every other installed pack,
// so that an object may carry an icon of any. A pack is a folder of the store with a manifest and its
// drawings; every drawing passes CleanSVG when the pack is installed and again when it is loaded, so one put
// into the folder by hand is cleaned too, and nothing but shapes is ever printed into a page.
type IconPacks struct {
	store      *AppearanceStore
	builtIn    *Icons
	appearance adapter.AppearanceRepository

	mu   sync.Mutex
	sets map[string]iconSet // by the user's own folder and the pack in use
}

// iconSet is the icons of one user on one pack, as loaded at a stamp of the folders.
type iconSet struct {
	stamp   string
	icons   *Icons
	sources map[string]string // the pack each drawing that is not Linkwy's own comes from, by the drawing's name
}

// NewIconPacks returns the packs on the store, over the built-in pack.
func NewIconPacks(store *AppearanceStore, builtIn *Icons, appearance adapter.AppearanceRepository) *IconPacks {
	return &IconPacks{store: store, builtIn: builtIn, appearance: appearance, sets: map[string]iconSet{}}
}

// Install keeps a pack from the files ReadZip handed on, in the scope given, under the name its manifest
// gives, and returns the manifest. Every file but the manifest must be an .svg, and each is kept as
// CleanSVG returns it. It fails with ErrIconPack on a file that is no drawing, on a pack with no drawing,
// and on a name the user already has a pack by — Linkwy's own among them — and with ErrManifest on a
// manifest that is none; nothing is kept from a pack that was refused.
func (p *IconPacks) Install(user uuid.UUID, scope AppearanceScope, entries []ZipEntry) (Manifest, error) {
	iconPackWrites.Lock()
	defer iconPackWrites.Unlock()
	manifest, err := InstallManifest(entries)
	if err != nil {
		return Manifest{}, err
	}
	if strings.EqualFold(manifest.Name, BuiltInIconPack) {
		return Manifest{}, fmt.Errorf("%w: %q is the name of Linkwy's own pack", ErrIconPack, manifest.Name)
	}
	if _, found := p.store.Find(user, AppearanceIcons, manifest.Name); found {
		return Manifest{}, fmt.Errorf("%w: a pack named %q is installed: remove it first", ErrIconPack, manifest.Name)
	}
	if err := p.store.Room(scope, AppearanceIcons); err != nil {
		return Manifest{}, fmt.Errorf("%w: %w", ErrIconPack, err)
	}
	cleaned := make(map[string]string, len(entries))
	for _, entry := range entries {
		if entry.Name == ThemeManifest {
			continue
		}
		name, isDrawing := strings.CutSuffix(entry.Name, drawingSuffix)
		if !isDrawing || !IsIconName(name) {
			return Manifest{}, fmt.Errorf("%w: %q is no drawing: a pack holds .svg files, each named as an icon is", ErrIconPack, entry.Name)
		}
		drawing, err := CleanSVG(entry.Data, drawingPrefixOf(manifest.Name, entry.Name))
		if err != nil {
			return Manifest{}, fmt.Errorf("%w: %q: %w", ErrIconPack, entry.Name, err)
		}
		cleaned[entry.Name] = drawing
	}
	if len(cleaned) == 0 {
		return Manifest{}, fmt.Errorf("%w: it holds no drawing", ErrIconPack)
	}
	// The manifest is written again from what was read of it, never as its bytes came.
	written, err := json.Marshal(manifest)
	if err != nil {
		return Manifest{}, fmt.Errorf("writing the manifest of %q: %w", manifest.Name, err)
	}
	if err := p.store.WriteFile(scope, AppearanceIcons, written, manifest.Name, ThemeManifest); err != nil {
		return Manifest{}, err
	}
	for file, drawing := range cleaned {
		if err := p.store.WriteFile(scope, AppearanceIcons, []byte(drawing), manifest.Name, file); err != nil {
			_ = p.store.Remove(scope, AppearanceIcons, manifest.Name) // half a pack is none
			return Manifest{}, err
		}
	}
	return manifest, nil
}

// List returns the packs a user may use beside Linkwy's own, the nearest of a name first: the user's own,
// then the installation's. A folder with no manifest that names it is no pack.
func (p *IconPacks) List(user uuid.UUID) []IconPack {
	var packs []IconPack
	seen := map[string]bool{}
	for _, scope := range p.store.Scopes(user, AppearanceIcons) {
		entries, err := p.store.List(scope, AppearanceIcons)
		if err != nil {
			logx.Warn("the icon packs of a folder could not be listed", logx.Err(err))
			continue
		}
		for _, entry := range entries {
			if !entry.Folder || seen[entry.Name] || strings.EqualFold(entry.Name, BuiltInIconPack) {
				continue
			}
			manifest, err := p.store.ReadManifest(scope, AppearanceIcons, entry.Name)
			if err != nil {
				continue
			}
			files, err := p.store.List(scope, AppearanceIcons, entry.Name)
			if err != nil {
				continue
			}
			drawings := 0
			for _, file := range files {
				if strings.HasSuffix(file.Name, drawingSuffix) {
					drawings++
				}
			}
			seen[entry.Name] = true
			packs = append(packs, IconPack{Manifest: manifest, Scope: scope, Drawings: drawings})
		}
	}
	return packs
}

// Remove takes a pack away from a scope. An account that used it draws with Linkwy's own from its next request.
func (p *IconPacks) Remove(scope AppearanceScope, name string) error {
	if strings.EqualFold(name, BuiltInIconPack) {
		return ErrAppearanceReadOnly
	}
	return p.store.Remove(scope, AppearanceIcons, name)
}

// For returns the icons a user draws with on a pack, under a key and a stamp: the key names the user's
// folder and the pack, and the stamp moves when a drawing of any installed pack does. A user with no pack
// installed, on Linkwy's own, gets the built-in icons under the empty key.
func (p *IconPacks) For(user uuid.UUID, pack string) (key, stamp string, icons *Icons) {
	packs := p.List(user)
	if len(packs) == 0 {
		return packKeyBuiltIn, "", p.builtIn
	}
	var stamps strings.Builder
	stamps.WriteString(pack)
	for _, found := range packs {
		folder, err := p.store.Stamp(found.Scope, AppearanceIcons, found.Manifest.Name)
		if err != nil {
			continue
		}
		stamps.WriteString(packStampJoiner + found.Manifest.Name + packStampJoiner + folder)
	}
	sum := sha256.Sum256([]byte(stamps.String()))
	stamp = hex.EncodeToString(sum[:])[:staticTagLen]
	key = p.store.Dir(p.store.Own(user), AppearanceIcons) + packStampJoiner + pack

	p.mu.Lock()
	defer p.mu.Unlock()
	if kept, ok := p.sets[key]; ok && kept.stamp == stamp {
		return key, stamp, kept.icons
	}
	over, extra, sources := map[string]string{}, map[string]string{}, map[string]string{}
	for _, found := range packs {
		into, inUse := extra, found.Manifest.Name == pack
		if inUse {
			into = over
		}
		for name, drawing := range p.drawings(found) {
			if _, taken := into[name]; taken {
				continue
			}
			into[name] = drawing
			if _, named := sources[name]; inUse || (!named && !p.builtIn.Has(name)) {
				sources[name] = found.Manifest.Name
			}
		}
	}
	icons = p.builtIn.Over(over, extra)
	for other := range p.sets {
		if len(p.sets) < iconSetsMax {
			break
		}
		if other != key {
			delete(p.sets, other) // made again when its user next asks
		}
	}
	p.sets[key] = iconSet{stamp: stamp, icons: icons, sources: sources}
	return key, stamp, icons
}

// ForRequest returns the icons the request's user draws with, under their key and stamp. The pack's name
// is read once a request; a request for nobody, and one whose appearance cannot be read, draws with
// Linkwy's own.
func (p *IconPacks) ForRequest(ctx echo.Context) (key, stamp string, icons funcmap.Icons) {
	owner := contextx.User(ctx)
	if owner == nil {
		return packKeyBuiltIn, "", p.builtIn
	}
	if found, ok := ctx.Get(keyRequestIcons).(requestIcons); ok {
		return found.key, found.stamp, found.icons
	}
	pack, read := contextx.IconPack(ctx)
	if !read {
		pack = domain.DefaultIconPack
		appearance, err := p.appearance.GetAppearance(ctx.Request().Context(), owner.ID)
		if err != nil {
			logx.Ctx(ctx).Error("the icon pack could not be read", logx.Err(err))
		} else {
			pack = appearance.IconPack
		}
		contextx.SetIconPack(ctx, pack)
	}
	found := requestIcons{}
	found.key, found.stamp, found.icons = p.For(owner.UUID, pack)
	ctx.Set(keyRequestIcons, found) // a request that prints a page and its parts reads the folders once
	return found.key, found.stamp, found.icons
}

// requestIcons is what one request draws with, kept on it once found.
type requestIcons struct {
	key, stamp string
	icons      *Icons
}

// Names returns the name of every drawing the request's user may give an object — Linkwy's, and those of
// every installed pack — and the pack each comes from where that is not Linkwy's own.
func (p *IconPacks) Names(ctx echo.Context) (names []string, sources map[string]string) {
	key, _, icons := p.ForRequest(ctx)
	set, ok := icons.(*Icons)
	if !ok {
		return nil, nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return set.Names(), p.sets[key].sources
}

// Object returns the icon an object is drawn with: the one it was given, where that is an emoji or a
// drawing the request's user still has, and otherwise the fallback — its kind's own.
func (p *IconPacks) Object(ctx echo.Context, chosen, fallback string) string {
	if chosen == "" {
		return fallback
	}
	if !IsIconName(chosen) {
		if len(chosen) > emojiMax {
			return fallback
		}
		return chosen
	}
	_, _, icons := p.ForRequest(ctx)
	if set, ok := icons.(*Icons); ok && set.Has(chosen) {
		return chosen
	}
	return fallback
}

// drawings reads a pack's drawings from its folder, each cleaned again, by the icon's name. A file that is
// no drawing is left out and named in the log.
func (p *IconPacks) drawings(pack IconPack) map[string]string {
	name := pack.Manifest.Name
	files, err := p.store.List(pack.Scope, AppearanceIcons, name)
	if err != nil {
		logx.Warn("an icon pack could not be listed", "pack", name, logx.Err(err))
		return nil
	}
	drawings := make(map[string]string, len(files))
	for i, file := range files {
		icon, isDrawing := strings.CutSuffix(file.Name, drawingSuffix)
		if i >= AppearanceFolderMax || !isDrawing || !IsIconName(icon) {
			continue
		}
		content, _, err := p.store.ReadFile(pack.Scope, AppearanceIcons, SVGMaxBytes, name, file.Name)
		if err != nil {
			continue
		}
		drawing, err := CleanSVG(content, drawingPrefixOf(name, file.Name))
		if err != nil {
			logx.Warn("a drawing of an icon pack was left out", "pack", name, "file", file.Name, logx.Err(err))
			continue
		}
		drawings[icon] = drawing
	}
	return drawings
}

// drawingPrefixOf returns what the ids of one drawing of one pack open on, so that no two drawings printed
// into a page share an id.
func drawingPrefixOf(pack, file string) string {
	sum := sha256.Sum256([]byte(pack + packStampJoiner + file))
	return drawingPrefix + hex.EncodeToString(sum[:])[:drawingSumLen] + "-"
}
