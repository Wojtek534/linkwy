package repository

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/attachment"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/ent/catalogtotag"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/documenttocatalog"
	"github.com/wojtek534/linkwy/app/ent/documenttotag"
	"github.com/wojtek534/linkwy/app/ent/documenttoworkpod"
	"github.com/wojtek534/linkwy/app/ent/pin"
	"github.com/wojtek534/linkwy/app/ent/rule"
	"github.com/wojtek534/linkwy/app/ent/tag"
	"github.com/wojtek534/linkwy/app/ent/userappearance"
	"github.com/wojtek534/linkwy/app/ent/usersetting"
	"github.com/wojtek534/linkwy/app/ent/workpod"
	"github.com/wojtek534/linkwy/app/ent/workpodtotag"
	"github.com/wojtek534/linkwy/app/ent/workpodtoworkspace"
	"github.com/wojtek534/linkwy/app/ent/workspace"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// archiveBatch is how many values one query of the archive names, and how many rows one statement writes:
// under what SQLite takes in one statement, whatever the row's width.
const archiveBatch = 400

// ArchiveRepository reads an account's whole library as an archive's records and writes one back. Every
// query names its user. Its caller gives it a client that stands in one transaction: the read is then one
// moment's, and the write whole or not at all.
type ArchiveRepository struct {
	orm *ent.Client
}

// NewArchiveRepository returns an ArchiveRepository on the given client.
func NewArchiveRepository(orm *ent.Client) *ArchiveRepository {
	return &ArchiveRepository{orm: orm}
}

// LibraryEmpty reports whether the account holds no document, catalog, tag, rule, workpod, workspace or
// pin, in the Trash or out of it.
func (r *ArchiveRepository) LibraryEmpty(ctx context.Context, userID int) (bool, error) {
	kinds := []func() (bool, error){
		func() (bool, error) { return r.orm.Document.Query().Where(document.UserID(userID)).Exist(ctx) },
		func() (bool, error) { return r.orm.Catalog.Query().Where(catalog.UserID(userID)).Exist(ctx) },
		func() (bool, error) { return r.orm.Tag.Query().Where(tag.UserID(userID)).Exist(ctx) },
		func() (bool, error) { return r.orm.Rule.Query().Where(rule.UserID(userID)).Exist(ctx) },
		func() (bool, error) { return r.orm.Workpod.Query().Where(workpod.UserID(userID)).Exist(ctx) },
		func() (bool, error) { return r.orm.Workspace.Query().Where(workspace.UserID(userID)).Exist(ctx) },
		func() (bool, error) { return r.orm.Pin.Query().Where(pin.UserID(userID)).Exist(ctx) },
	}
	for _, holds := range kinds {
		some, err := holds()
		if err != nil {
			return false, fmt.Errorf("looking into the library of user %d: %w", userID, err)
		}
		if some {
			return false, nil
		}
	}
	return true, nil
}

// EmptyLibrary removes every object of the account, with its places and its pins. What stands between
// two objects goes with either of them.
func (r *ArchiveRepository) EmptyLibrary(ctx context.Context, userID int) error {
	kinds := []func() (int, error){
		func() (int, error) { return r.orm.Pin.Delete().Where(pin.UserID(userID)).Exec(ctx) },
		func() (int, error) { return r.orm.Rule.Delete().Where(rule.UserID(userID)).Exec(ctx) },
		func() (int, error) { return r.orm.Workspace.Delete().Where(workspace.UserID(userID)).Exec(ctx) },
		func() (int, error) { return r.orm.Workpod.Delete().Where(workpod.UserID(userID)).Exec(ctx) },
		func() (int, error) { return r.orm.Document.Delete().Where(document.UserID(userID)).Exec(ctx) },
		func() (int, error) {
			return r.orm.Catalog.Update().Where(catalog.UserID(userID)).ClearParentCatalogID().Save(ctx)
		},
		func() (int, error) { return r.orm.Catalog.Delete().Where(catalog.UserID(userID)).Exec(ctx) },
		func() (int, error) { return r.orm.Tag.Delete().Where(tag.UserID(userID)).Exec(ctx) },
	}
	for _, remove := range kinds {
		if _, err := remove(); err != nil {
			return fmt.Errorf("emptying the library of user %d: %w", userID, err)
		}
	}
	return nil
}

// ExportLibrary returns the account's library as an archive's records: every link, note, catalog, tag,
// rule, workpod, workspace and pin, live and in the Trash, each under its UUID and naming the others by
// theirs; the Dashboard's, the appearance's and the services' choices; and the icons of its links' sites.
// A rule or a pin whose object is gone, and a header that stands in no workpod, are left out; an object in
// the Trash whose row has no day of deleting takes the day it last changed. It holds no
// secret and no path of one computer. The manifest and the files of a look are its caller's to add.
func (r *ArchiveRepository) ExportLibrary(ctx context.Context, userID int) (*domain.Archive, error) {
	export := &archiveExport{orm: r.orm, userID: userID, archive: &domain.Archive{}}
	steps := []func(context.Context) error{
		export.tags, export.catalogs, export.documents, export.rules, export.workpods, export.workspaces,
		export.pins, export.settings, export.icons,
	}
	for _, step := range steps {
		if err := step(ctx); err != nil {
			return nil, fmt.Errorf("reading the library of user %d: %w", userID, err)
		}
	}
	sortArchive(export.archive)
	return export.archive, nil
}

// sortArchive puts every kind's records in the order of their UUIDs, and each object's places in the order
// of their positions: an archive of one library is then the same list whatever rows the library stands in.
// A workpod's lines keep their own order, which is the workpod's.
func sortArchive(a *domain.Archive) {
	byUUID := func(x, y uuid.UUID) int { return bytes.Compare(x[:], y[:]) }
	places := func(list []domain.ArchivePlace) {
		slices.SortFunc(list, func(x, y domain.ArchivePlace) int {
			return cmp.Or(cmp.Compare(x.Order, y.Order), byUUID(x.UUID, y.UUID))
		})
	}
	slices.SortFunc(a.Tags, func(x, y domain.ArchiveTag) int { return byUUID(x.UUID, y.UUID) })
	slices.SortFunc(a.Catalogs, func(x, y domain.ArchiveCatalog) int { return byUUID(x.UUID, y.UUID) })
	slices.SortFunc(a.Links, func(x, y domain.ArchiveLink) int { return byUUID(x.UUID, y.UUID) })
	slices.SortFunc(a.Notes, func(x, y domain.ArchiveNote) int { return byUUID(x.UUID, y.UUID) })
	slices.SortFunc(a.Rules, func(x, y domain.ArchiveRule) int { return byUUID(x.UUID, y.UUID) })
	slices.SortFunc(a.Workpods, func(x, y domain.ArchiveWorkpod) int { return byUUID(x.UUID, y.UUID) })
	slices.SortFunc(a.Workspaces, func(x, y domain.ArchiveWorkspace) int { return byUUID(x.UUID, y.UUID) })
	slices.SortFunc(a.Pins, func(x, y domain.ArchivePin) int { return byUUID(x.UUID, y.UUID) })
	for i := range a.Catalogs {
		places(a.Catalogs[i].Tags)
	}
	for i := range a.Links {
		places(a.Links[i].Catalogs)
		places(a.Links[i].Tags)
	}
	for i := range a.Notes {
		places(a.Notes[i].Catalogs)
		places(a.Notes[i].Tags)
	}
	for i := range a.Workpods {
		places(a.Workpods[i].Tags)
	}
	for i := range a.Workspaces {
		slices.SortFunc(a.Workspaces[i].Cards, func(x, y domain.ArchiveCard) int {
			return cmp.Or(cmp.Compare(x.Order, y.Order), byUUID(x.Workpod, y.Workpod))
		})
	}
}

// archiveExport is one reading of a library: the archive being filled, and each object's UUID by its row.
type archiveExport struct {
	orm     *ent.Client
	userID  int
	archive *domain.Archive

	tagIDs       map[int]uuid.UUID
	catalogIDs   map[int]uuid.UUID
	linkIDs      map[int]uuid.UUID
	noteIDs      map[int]uuid.UUID
	headers      map[int]*ent.Document
	workpodIDs   map[int]uuid.UUID
	workspaceIDs map[int]uuid.UUID
}

func (e *archiveExport) tags(ctx context.Context) error {
	rows, err := e.orm.Tag.Query().Where(tag.UserID(e.userID)).Order(ent.Asc(tag.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	e.tagIDs = make(map[int]uuid.UUID, len(rows))
	for _, row := range rows {
		e.tagIDs[row.ID] = row.UUID
		e.archive.Tags = append(e.archive.Tags, domain.ArchiveTag{
			UUID: row.UUID, Name: row.Name, Description: row.Description, Color: row.Color, Icon: row.Icon, Order: row.Order,
			Source: row.TagSource, CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
		})
	}
	return nil
}

func (e *archiveExport) catalogs(ctx context.Context) error {
	rows, err := e.orm.Catalog.Query().Where(catalog.UserID(e.userID)).Order(ent.Asc(catalog.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	links, err := e.orm.CatalogToTag.Query().Where(catalogtotag.HasCatalogWith(catalog.UserID(e.userID))).Order(ent.Asc(catalogtotag.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	places := map[int][]domain.ArchivePlace{}
	for _, link := range links {
		if id, held := e.tagIDs[link.TagID]; held {
			places[link.CatalogID] = append(places[link.CatalogID], domain.ArchivePlace{UUID: id, Order: link.Order})
		}
	}
	e.catalogIDs = make(map[int]uuid.UUID, len(rows))
	for _, row := range rows {
		e.catalogIDs[row.ID] = row.UUID
	}
	for _, row := range rows {
		record := domain.ArchiveCatalog{
			UUID: row.UUID, Name: row.Name, Color: row.Color, Icon: row.Icon, Order: row.Order, State: row.CatalogState, Source: row.CatalogSource,
			CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(), DeletedAt: trashDay(row.CatalogState == domain.CatalogStateDeleted, row.DeletedAt, row.UpdatedAt), Tags: placesOf(places[row.ID]),
		}
		if row.ParentCatalogID != nil {
			if parent, held := e.catalogIDs[*row.ParentCatalogID]; held {
				record.Parent = &parent
			}
		}
		e.archive.Catalogs = append(e.archive.Catalogs, record)
	}
	return nil
}

func (e *archiveExport) documents(ctx context.Context) error {
	rows, err := e.orm.Document.Query().Where(document.UserID(e.userID)).Order(ent.Asc(document.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	inCatalogs, err := e.orm.DocumentToCatalog.Query().Where(documenttocatalog.HasDocumentWith(document.UserID(e.userID))).Order(ent.Asc(documenttocatalog.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	inTags, err := e.orm.DocumentToTag.Query().Where(documenttotag.HasDocumentWith(document.UserID(e.userID))).Order(ent.Asc(documenttotag.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	catalogs, tags := map[int][]domain.ArchivePlace{}, map[int][]domain.ArchivePlace{}
	for _, link := range inCatalogs {
		if id, held := e.catalogIDs[link.CatalogID]; held {
			catalogs[link.DocumentID] = append(catalogs[link.DocumentID], domain.ArchivePlace{UUID: id, Order: link.Order})
		}
	}
	for _, link := range inTags {
		if id, held := e.tagIDs[link.TagID]; held {
			tags[link.DocumentID] = append(tags[link.DocumentID], domain.ArchivePlace{UUID: id, Order: link.Order})
		}
	}
	e.linkIDs, e.noteIDs, e.headers = map[int]uuid.UUID{}, map[int]uuid.UUID{}, map[int]*ent.Document{}
	for _, row := range rows {
		switch row.DocumentType {
		case domain.DocumentTypeLink:
			e.linkIDs[row.ID] = row.UUID
			e.archive.Links = append(e.archive.Links, domain.ArchiveLink{
				UUID: row.UUID, URL: row.URL, Title: row.Title, Heading: row.Header, Description: row.Description, Content: row.Content,
				State: row.DocumentState, Source: row.DocumentSource, Edited: row.HasDocumentChanged, Order: row.Order,
				CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(), LastUsedAt: utcOf(row.LastUsedAt), DeletedAt: trashDay(row.DocumentState == domain.DocumentStateDeleted, row.DeletedAt, row.UpdatedAt),
				Catalogs: placesOf(catalogs[row.ID]), Tags: placesOf(tags[row.ID]),
			})
		case domain.DocumentTypeNote:
			e.noteIDs[row.ID] = row.UUID
			state := row.DocumentState
			if state != domain.DocumentStateDeleted {
				state = domain.DocumentStateActive
			}
			e.archive.Notes = append(e.archive.Notes, domain.ArchiveNote{
				UUID: row.UUID, Title: row.Title, Content: row.Content, State: state, Source: row.DocumentSource, Order: row.Order,
				CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(), DeletedAt: trashDay(state == domain.DocumentStateDeleted, row.DeletedAt, row.UpdatedAt),
				Catalogs: placesOf(catalogs[row.ID]), Tags: placesOf(tags[row.ID]),
			})
		case domain.DocumentTypeHeader:
			e.headers[row.ID] = row
		}
	}
	return nil
}

func (e *archiveExport) rules(ctx context.Context) error {
	rows, err := e.orm.Rule.Query().Where(rule.UserID(e.userID)).Order(ent.Asc(rule.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		targets := e.catalogIDs
		if row.RuleType == domain.RuleTypeTag {
			targets = e.tagIDs
		}
		target, held := targets[row.ObjectID]
		if !held {
			continue
		}
		e.archive.Rules = append(e.archive.Rules, domain.ArchiveRule{
			UUID: row.UUID, Type: row.RuleType, Target: target, MatchType: row.MatchType, Pattern: row.MatchPattern, Active: row.IsActive,
			CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
		})
	}
	return nil
}

func (e *archiveExport) workpods(ctx context.Context) error {
	rows, err := e.orm.Workpod.Query().Where(workpod.UserID(e.userID)).Order(ent.Asc(workpod.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	inTags, err := e.orm.WorkpodToTag.Query().Where(workpodtotag.HasWorkpodWith(workpod.UserID(e.userID))).Order(ent.Asc(workpodtotag.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	held, err := e.orm.DocumentToWorkpod.Query().Where(documenttoworkpod.HasWorkpodWith(workpod.UserID(e.userID))).
		Order(ent.Asc(documenttoworkpod.FieldOrder), ent.Asc(documenttoworkpod.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	tags, lines := map[int][]domain.ArchivePlace{}, map[int][]domain.ArchiveLine{}
	for _, link := range inTags {
		if id, known := e.tagIDs[link.TagID]; known {
			tags[link.WorkpodID] = append(tags[link.WorkpodID], domain.ArchivePlace{UUID: id, Order: link.Order})
		}
	}
	for _, link := range held {
		if header, isHeader := e.headers[link.DocumentID]; isHeader {
			lines[link.WorkpodID] = append(lines[link.WorkpodID], domain.ArchiveLine{Header: &domain.ArchiveHeader{
				UUID: header.UUID, Title: header.Title, Description: header.Description, CreatedAt: header.CreatedAt.UTC(), UpdatedAt: header.UpdatedAt.UTC(),
			}})
			delete(e.headers, link.DocumentID) // a header is one workpod's line, once
			continue
		}
		id, known := e.linkIDs[link.DocumentID]
		if !known {
			id, known = e.noteIDs[link.DocumentID]
		}
		if known {
			lines[link.WorkpodID] = append(lines[link.WorkpodID], domain.ArchiveLine{Document: &id})
		}
	}
	e.workpodIDs = make(map[int]uuid.UUID, len(rows))
	for _, row := range rows {
		e.workpodIDs[row.ID] = row.UUID
		kept := lines[row.ID]
		if kept == nil {
			kept = []domain.ArchiveLine{}
		}
		e.archive.Workpods = append(e.archive.Workpods, domain.ArchiveWorkpod{
			UUID: row.UUID, Name: row.Name, Color: row.Color, Icon: row.Icon, State: row.WorkpodState, Source: row.WorkpodSource,
			CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(), ChangedAt: utcOf(row.LastDocumentChangeAt), DeletedAt: trashDay(row.WorkpodState == domain.WorkpodStateDeleted, row.DeletedAt, row.UpdatedAt),
			Tags: placesOf(tags[row.ID]), Lines: kept,
		})
	}
	return nil
}

func (e *archiveExport) workspaces(ctx context.Context) error {
	rows, err := e.orm.Workspace.Query().Where(workspace.UserID(e.userID)).Order(ent.Asc(workspace.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	shown, err := e.orm.WorkpodToWorkspace.Query().Where(workpodtoworkspace.HasWorkspaceWith(workspace.UserID(e.userID))).
		Order(ent.Asc(workpodtoworkspace.FieldOrder), ent.Asc(workpodtoworkspace.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	cards := map[int][]domain.ArchiveCard{}
	for _, link := range shown {
		if id, known := e.workpodIDs[link.WorkpodID]; known {
			cards[link.WorkspaceID] = append(cards[link.WorkspaceID], domain.ArchiveCard{Workpod: id, Size: link.WorkpodSize, Limit: link.DocumentLimit, Color: link.Color, Order: link.Order})
		}
	}
	e.workspaceIDs = make(map[int]uuid.UUID, len(rows))
	for _, row := range rows {
		e.workspaceIDs[row.ID] = row.UUID
		kept := cards[row.ID]
		if kept == nil {
			kept = []domain.ArchiveCard{}
		}
		e.archive.Workspaces = append(e.archive.Workspaces, domain.ArchiveWorkspace{
			UUID: row.UUID, Name: row.Name, Color: row.Color, Icon: row.Icon, Order: row.Order, State: row.WorkspaceState, Source: row.WorkspaceSource,
			CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(), DeletedAt: trashDay(row.WorkspaceState == domain.WorkspaceStateDeleted, row.DeletedAt, row.UpdatedAt), Cards: kept,
		})
	}
	return nil
}

func (e *archiveExport) pins(ctx context.Context) error {
	rows, err := e.orm.Pin.Query().Where(pin.UserID(e.userID)).Order(ent.Asc(pin.FieldID)).All(ctx)
	if err != nil {
		return err
	}
	kinds := map[domain.PinType]map[int]uuid.UUID{
		domain.PinTypeLink: e.linkIDs, domain.PinTypeNote: e.noteIDs, domain.PinTypeCatalog: e.catalogIDs,
		domain.PinTypeWorkspace: e.workspaceIDs, domain.PinTypeWorkpod: e.workpodIDs,
	}
	for _, row := range rows {
		if object, held := kinds[row.PinType][row.ObjectID]; held {
			e.archive.Pins = append(e.archive.Pins, domain.ArchivePin{UUID: row.UUID, Type: row.PinType, Target: row.PinTarget, Object: object, CreatedAt: row.CreatedAt.UTC()})
		}
	}
	return nil
}

func (e *archiveExport) settings(ctx context.Context) error {
	groups, err := dashboardIn(ctx, e.orm, e.userID)
	if err != nil {
		return err
	}
	for _, group := range groups {
		e.archive.Settings.Dashboard = append(e.archive.Settings.Dashboard, domain.ArchiveDashboardGroup(group))
	}
	e.archive.Settings.Appearance = domain.ArchiveAppearance{Mode: domain.AppearanceModeSystem, Theme: domain.DefaultTheme, IconPack: domain.DefaultIconPack, Snippets: []string{}}
	look, err := e.orm.UserAppearance.Query().Where(userappearance.UserID(e.userID)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return err
	}
	if err == nil {
		size := 0
		if look.FontSize != nil {
			size = *look.FontSize
		}
		e.archive.Settings.Appearance = domain.ArchiveAppearance{
			Mode: look.Mode, Theme: look.Theme, AccentColor: look.AccentColor, FontInterface: look.FontInterface, FontText: look.FontText,
			NoteWidth: look.NoteWidth, NoteSpacing: look.NoteSpacing, NoteHeadings: look.NoteHeadings, NoteCode: look.NoteCode,
			FontMonospace: look.FontMonospace, FontSize: size, Snippets: append([]string{}, look.Snippets...), IconPack: look.IconPack,
		}
	}
	setting, err := e.orm.UserSetting.Query().Where(usersetting.UserID(e.userID)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return err
	}
	if err == nil {
		e.archive.Settings.Services = domain.ArchiveServices{UseIconService: setting.UseIconService, CheckUpdates: setting.CheckUpdates}
	}
	return nil
}

// icons reads the icon of each site of the account's links that has one an archive can carry.
func (e *archiveExport) icons(ctx context.Context) error {
	var sites []string
	for _, link := range e.archive.Links {
		if site := domain.SiteOf(link.URL); domain.ArchiveSiteFits(site) {
			sites = append(sites, site)
		}
	}
	slices.Sort(sites)
	for batch := range slices.Chunk(slices.Compact(sites), archiveBatch) {
		rows, err := e.orm.Attachment.Query().
			Where(attachment.AttachmentTypeEQ(domain.AttachmentTypeFavicon), attachment.DomainIn(batch...)).
			WithBinary().Order(ent.Asc(attachment.FieldDomain), ent.Asc(attachment.FieldID)).All(ctx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			known := len(e.archive.SiteIcons) > 0 && e.archive.SiteIcons[len(e.archive.SiteIcons)-1].Site == row.Domain
			if known || row.Edges.Binary == nil || len(row.Edges.Binary.BinaryContent) == 0 || !slices.Contains(domain.ArchiveIconEndings, row.Extension) {
				continue
			}
			e.archive.SiteIcons = append(e.archive.SiteIcons, domain.ArchiveIcon{Site: row.Domain, Extension: row.Extension, Data: row.Edges.Binary.BinaryContent, ContentType: row.ContentType})
		}
	}
	return nil
}

// trashDay returns the day an object went to the Trash, as an archive holds it: none for an object that is
// not there, whatever its row says, and for one that is there with no day, the day it last changed. An
// archive is then one its own checks pass, whatever a row was left as.
func trashDay(deleted bool, at *time.Time, changed time.Time) *time.Time {
	if !deleted {
		return nil
	}
	if at == nil {
		at = &changed
	}
	return utcOf(at)
}

// placesOf returns the places, or an empty list where there are none, so that an archive writes [].
func placesOf(places []domain.ArchivePlace) []domain.ArchivePlace {
	if places == nil {
		return []domain.ArchivePlace{}
	}
	return places
}
