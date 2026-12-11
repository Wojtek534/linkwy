package repository

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/pin"
	"github.com/wojtek534/linkwy/app/ent/rule"
	"github.com/wojtek534/linkwy/app/ent/tag"
	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/ent/userappearance"
	"github.com/wojtek534/linkwy/app/ent/usersetting"
	"github.com/wojtek534/linkwy/app/ent/workpod"
	"github.com/wojtek534/linkwy/app/ent/workspace"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// ImportLibrary writes an archive as the account's library. The archive is one that passed its checks:
// this trusts its references and writes them. Where options.Replace says so the account's library is
// emptied first; then the library is found empty, or the import fails with domain.ErrLibraryNotEmpty —
// inside the caller's transaction, so of two imports at once into one empty library the second finds the
// first's objects. Each object keeps its UUID where no row of any account holds it, and takes a new one
// where one does. A link the options report is left out, with its places and its pins; a link the archive
// holds no title of is written as still to be fetched. The first run ends.
func (r *ArchiveRepository) ImportLibrary(ctx context.Context, userID int, archive *domain.Archive, options domain.ArchiveImport) (domain.ArchiveImported, error) {
	if options.Replace {
		if err := r.EmptyLibrary(ctx, userID); err != nil {
			return domain.ArchiveImported{}, err
		}
	}
	empty, err := r.LibraryEmpty(ctx, userID)
	if err != nil {
		return domain.ArchiveImported{}, err
	}
	if !empty {
		return domain.ArchiveImported{}, domain.ErrLibraryNotEmpty
	}
	run := &archiveImport{orm: r.orm, userID: userID, archive: archive, options: options}
	steps := []func(context.Context) error{
		run.rename, run.tags, run.catalogs, run.documents, run.places, run.rules, run.workpods, run.workspaces,
		run.pins, run.settings, run.icons, run.finish,
	}
	for _, step := range steps {
		if err := step(ctx); err != nil {
			return domain.ArchiveImported{}, fmt.Errorf("writing the archive as the library of user %d: %w", userID, err)
		}
	}
	return run.imported, nil
}

// archiveImport is one writing of an archive: the row each object was written as, by its UUID in the
// archive, and the UUID it was written under where that is another.
type archiveImport struct {
	orm      *ent.Client
	userID   int
	archive  *domain.Archive
	options  domain.ArchiveImport
	imported domain.ArchiveImported

	// renamed holds the new UUID of each object whose own some row already held. One map serves every kind:
	// two objects of an archive that share a UUID across kinds would take one new UUID, each in its own table.
	renamed       map[uuid.UUID]uuid.UUID
	tagRows       map[uuid.UUID]int
	catalogRows   map[uuid.UUID]int
	documentRows  map[uuid.UUID]int
	workpodRows   map[uuid.UUID]int
	workspaceRows map[uuid.UUID]int
}

// as returns the UUID an object of the archive is written under.
func (i *archiveImport) as(id uuid.UUID) uuid.UUID {
	if renamed, taken := i.renamed[id]; taken {
		return renamed
	}
	return id
}

// rename gives a new UUID to every object of the archive whose own some row already holds: a UUID is
// unique in its table across every account.
func (i *archiveImport) rename(ctx context.Context) error {
	i.renamed = map[uuid.UUID]uuid.UUID{}
	a := i.archive
	var documents, catalogs, tags, rules, workpods, workspaces, pins []uuid.UUID
	for _, record := range a.Links {
		documents = append(documents, record.UUID)
	}
	for _, record := range a.Notes {
		documents = append(documents, record.UUID)
	}
	for _, record := range a.Catalogs {
		catalogs = append(catalogs, record.UUID)
	}
	for _, record := range a.Tags {
		tags = append(tags, record.UUID)
	}
	for _, record := range a.Rules {
		rules = append(rules, record.UUID)
	}
	for _, record := range a.Workpods {
		workpods = append(workpods, record.UUID)
		for _, line := range record.Lines {
			if line.Header != nil {
				documents = append(documents, line.Header.UUID)
			}
		}
	}
	for _, record := range a.Workspaces {
		workspaces = append(workspaces, record.UUID)
	}
	for _, record := range a.Pins {
		pins = append(pins, record.UUID)
	}
	tables := []struct {
		ids  []uuid.UUID
		held func(batch []uuid.UUID) ([]uuid.UUID, error)
	}{
		{documents, func(batch []uuid.UUID) ([]uuid.UUID, error) {
			rows, err := i.orm.Document.Query().Where(document.UUIDIn(batch...)).Select(document.FieldUUID).All(ctx)
			return uuidsOf(rows, func(row *ent.Document) uuid.UUID { return row.UUID }), err
		}},
		{catalogs, func(batch []uuid.UUID) ([]uuid.UUID, error) {
			rows, err := i.orm.Catalog.Query().Where(catalog.UUIDIn(batch...)).Select(catalog.FieldUUID).All(ctx)
			return uuidsOf(rows, func(row *ent.Catalog) uuid.UUID { return row.UUID }), err
		}},
		{tags, func(batch []uuid.UUID) ([]uuid.UUID, error) {
			rows, err := i.orm.Tag.Query().Where(tag.UUIDIn(batch...)).Select(tag.FieldUUID).All(ctx)
			return uuidsOf(rows, func(row *ent.Tag) uuid.UUID { return row.UUID }), err
		}},
		{rules, func(batch []uuid.UUID) ([]uuid.UUID, error) {
			rows, err := i.orm.Rule.Query().Where(rule.UUIDIn(batch...)).Select(rule.FieldUUID).All(ctx)
			return uuidsOf(rows, func(row *ent.Rule) uuid.UUID { return row.UUID }), err
		}},
		{workpods, func(batch []uuid.UUID) ([]uuid.UUID, error) {
			rows, err := i.orm.Workpod.Query().Where(workpod.UUIDIn(batch...)).Select(workpod.FieldUUID).All(ctx)
			return uuidsOf(rows, func(row *ent.Workpod) uuid.UUID { return row.UUID }), err
		}},
		{workspaces, func(batch []uuid.UUID) ([]uuid.UUID, error) {
			rows, err := i.orm.Workspace.Query().Where(workspace.UUIDIn(batch...)).Select(workspace.FieldUUID).All(ctx)
			return uuidsOf(rows, func(row *ent.Workspace) uuid.UUID { return row.UUID }), err
		}},
		{pins, func(batch []uuid.UUID) ([]uuid.UUID, error) {
			rows, err := i.orm.Pin.Query().Where(pin.UUIDIn(batch...)).Select(pin.FieldUUID).All(ctx)
			return uuidsOf(rows, func(row *ent.Pin) uuid.UUID { return row.UUID }), err
		}},
	}
	for _, table := range tables {
		for batch := range slices.Chunk(table.ids, archiveBatch) {
			held, err := table.held(batch)
			if err != nil {
				return fmt.Errorf("looking for the archive's UUIDs: %w", err)
			}
			for _, id := range held {
				i.renamed[id] = domain.NewUUID()
			}
		}
	}
	i.imported.Renamed = len(i.renamed)
	return nil
}

// uuidsOf returns the UUID of each row.
func uuidsOf[T any](rows []T, of func(T) uuid.UUID) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, of(row))
	}
	return ids
}

// inBatches hands the builders to save a batch at a time.
func inBatches[B any](builders []B, save func(batch []B) error) error {
	for batch := range slices.Chunk(builders, archiveBatch) {
		if err := save(batch); err != nil {
			return err
		}
	}
	return nil
}

func (i *archiveImport) tags(ctx context.Context) error {
	builders := make([]*ent.TagCreate, 0, len(i.archive.Tags))
	for _, record := range i.archive.Tags {
		builders = append(builders, i.orm.Tag.Create().SetUUID(i.as(record.UUID)).SetUserID(i.userID).SetName(record.Name).
			SetDescription(record.Description).SetColor(record.Color).SetIcon(record.Icon).SetOrder(record.Order).SetTagSource(record.Source).
			SetCreatedAt(record.CreatedAt.UTC()).SetUpdatedAt(record.UpdatedAt.UTC()))
	}
	if err := inBatches(builders, func(batch []*ent.TagCreate) error { return i.orm.Tag.CreateBulk(batch...).Exec(ctx) }); err != nil {
		return fmt.Errorf("the tags: %w", err)
	}
	rows, err := i.orm.Tag.Query().Where(tag.UserID(i.userID)).Select(tag.FieldID, tag.FieldUUID).All(ctx)
	if err != nil {
		return fmt.Errorf("the tags: %w", err)
	}
	i.tagRows = make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		i.tagRows[row.UUID] = row.ID
	}
	i.imported.Counts.Tags = len(builders)
	return nil
}

// catalogs writes the catalogs a level at a time, so that each stands under a parent already written.
func (i *archiveImport) catalogs(ctx context.Context) error {
	parents := make(map[uuid.UUID]*uuid.UUID, len(i.archive.Catalogs))
	for _, record := range i.archive.Catalogs {
		parents[record.UUID] = record.Parent
	}
	levels := make([][]domain.ArchiveCatalog, domain.CatalogLevels)
	for _, record := range i.archive.Catalogs {
		level, err := domain.ArchiveCatalogLevel(parents, record.UUID)
		if err != nil {
			return err
		}
		levels[level] = append(levels[level], record)
	}
	i.catalogRows = make(map[uuid.UUID]int, len(i.archive.Catalogs))
	for level, records := range levels {
		builders := make([]*ent.CatalogCreate, 0, len(records))
		for _, record := range records {
			builder := i.orm.Catalog.Create().SetUUID(i.as(record.UUID)).SetUserID(i.userID).SetLevel(level).SetName(record.Name).
				SetIcon(record.Icon).SetOrder(record.Order).SetCatalogState(record.State).SetCatalogSource(record.Source).
				SetCreatedAt(record.CreatedAt.UTC()).SetUpdatedAt(record.UpdatedAt.UTC()).SetNillableDeletedAt(utcOf(record.DeletedAt))
			if record.Color != "" {
				builder.SetColor(record.Color)
			}
			if record.Parent != nil {
				builder.SetParentCatalogID(i.catalogRows[i.as(*record.Parent)])
			}
			builders = append(builders, builder)
		}
		if err := inBatches(builders, func(batch []*ent.CatalogCreate) error { return i.orm.Catalog.CreateBulk(batch...).Exec(ctx) }); err != nil {
			return fmt.Errorf("the catalogs: %w", err)
		}
		rows, err := i.orm.Catalog.Query().Where(catalog.UserID(i.userID), catalog.Level(level)).Select(catalog.FieldID, catalog.FieldUUID).All(ctx)
		if err != nil {
			return fmt.Errorf("the catalogs: %w", err)
		}
		for _, row := range rows {
			i.catalogRows[row.UUID] = row.ID
		}
	}
	i.imported.Counts.Catalogs = len(i.archive.Catalogs)
	return nil
}

// documents writes the links, the notes and the workpods' headers, which are rows of one table.
func (i *archiveImport) documents(ctx context.Context) error {
	var builders []*ent.DocumentCreate
	for _, record := range i.archive.Links {
		if i.options.Reported[record.UUID] {
			continue
		}
		id, state := i.as(record.UUID), domain.DocumentStateActive
		switch {
		case record.State == domain.DocumentStateDeleted:
			state = domain.DocumentStateDeleted
		case record.Title == "":
			state = domain.DocumentStateProcessing
			i.imported.Fetch = append(i.imported.Fetch, id)
		}
		builders = append(builders, i.orm.Document.Create().SetUUID(id).SetUserID(i.userID).SetDocumentType(domain.DocumentTypeLink).
			SetDocumentState(state).SetDocumentSource(record.Source).SetURL(record.URL).SetDomain(domain.SiteOf(record.URL)).
			SetTitle(record.Title).SetHeader(record.Heading).SetDescription(record.Description).SetContent(record.Content).SetIsTrusted(i.options.Trusted[record.URL]).
			SetHasDocumentChanged(record.Edited).SetOrder(record.Order).SetCreatedAt(record.CreatedAt.UTC()).SetUpdatedAt(record.UpdatedAt.UTC()).
			SetNillableLastUsedAt(utcOf(record.LastUsedAt)).SetNillableDeletedAt(utcOf(record.DeletedAt)))
		i.imported.Counts.Links++
	}
	for _, record := range i.archive.Notes {
		builders = append(builders, i.orm.Document.Create().SetUUID(i.as(record.UUID)).SetUserID(i.userID).SetDocumentType(domain.DocumentTypeNote).
			SetDocumentState(record.State).SetDocumentSource(record.Source).SetTitle(record.Title).SetContent(record.Content).SetOrder(record.Order).
			SetCreatedAt(record.CreatedAt.UTC()).SetUpdatedAt(record.UpdatedAt.UTC()).SetNillableDeletedAt(utcOf(record.DeletedAt)))
	}
	for _, record := range i.archive.Workpods {
		for _, line := range record.Lines {
			if header := line.Header; header != nil {
				builders = append(builders, i.orm.Document.Create().SetUUID(i.as(header.UUID)).SetUserID(i.userID).SetDocumentType(domain.DocumentTypeHeader).
					SetTitle(header.Title).SetDescription(header.Description).SetCreatedAt(header.CreatedAt.UTC()).SetUpdatedAt(header.UpdatedAt.UTC()))
			}
		}
	}
	if err := inBatches(builders, func(batch []*ent.DocumentCreate) error { return i.orm.Document.CreateBulk(batch...).Exec(ctx) }); err != nil {
		return fmt.Errorf("the links and the notes: %w", err)
	}
	rows, err := i.orm.Document.Query().Where(document.UserID(i.userID)).Select(document.FieldID, document.FieldUUID).All(ctx)
	if err != nil {
		return fmt.Errorf("the links and the notes: %w", err)
	}
	i.documentRows = make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		i.documentRows[row.UUID] = row.ID
	}
	i.imported.Counts.Notes = len(i.archive.Notes)
	return nil
}

// places puts the links, the notes and the catalogs into their catalogs and tags.
func (i *archiveImport) places(ctx context.Context) error {
	var (
		inCatalogs []*ent.DocumentToCatalogCreate
		inTags     []*ent.DocumentToTagCreate
		tagged     []*ent.CatalogToTagCreate
	)
	put := func(id uuid.UUID, catalogs, tags []domain.ArchivePlace) {
		row, written := i.documentRows[i.as(id)]
		if !written {
			return // a reported link has no places
		}
		for _, place := range catalogs {
			inCatalogs = append(inCatalogs, i.orm.DocumentToCatalog.Create().SetDocumentID(row).SetCatalogID(i.catalogRows[i.as(place.UUID)]).SetOrder(place.Order))
		}
		for _, place := range tags {
			inTags = append(inTags, i.orm.DocumentToTag.Create().SetDocumentID(row).SetTagID(i.tagRows[i.as(place.UUID)]).SetOrder(place.Order))
		}
	}
	for _, record := range i.archive.Links {
		put(record.UUID, record.Catalogs, record.Tags)
	}
	for _, record := range i.archive.Notes {
		put(record.UUID, record.Catalogs, record.Tags)
	}
	for _, record := range i.archive.Catalogs {
		for _, place := range record.Tags {
			tagged = append(tagged, i.orm.CatalogToTag.Create().SetCatalogID(i.catalogRows[i.as(record.UUID)]).SetTagID(i.tagRows[i.as(place.UUID)]).SetOrder(place.Order))
		}
	}
	if err := inBatches(inCatalogs, func(batch []*ent.DocumentToCatalogCreate) error {
		return i.orm.DocumentToCatalog.CreateBulk(batch...).Exec(ctx)
	}); err != nil {
		return fmt.Errorf("the catalogs' links and notes: %w", err)
	}
	if err := inBatches(inTags, func(batch []*ent.DocumentToTagCreate) error {
		return i.orm.DocumentToTag.CreateBulk(batch...).Exec(ctx)
	}); err != nil {
		return fmt.Errorf("the tags' links and notes: %w", err)
	}
	if err := inBatches(tagged, func(batch []*ent.CatalogToTagCreate) error { return i.orm.CatalogToTag.CreateBulk(batch...).Exec(ctx) }); err != nil {
		return fmt.Errorf("the catalogs' tags: %w", err)
	}
	return nil
}

func (i *archiveImport) rules(ctx context.Context) error {
	builders := make([]*ent.RuleCreate, 0, len(i.archive.Rules))
	for _, record := range i.archive.Rules {
		object := i.catalogRows[i.as(record.Target)]
		if record.Type == domain.RuleTypeTag {
			object = i.tagRows[i.as(record.Target)]
		}
		builders = append(builders, i.orm.Rule.Create().SetUUID(i.as(record.UUID)).SetUserID(i.userID).SetRuleType(record.Type).SetObjectID(object).
			SetMatchType(record.MatchType).SetMatchPattern(record.Pattern).SetIsActive(record.Active).
			SetCreatedAt(record.CreatedAt.UTC()).SetUpdatedAt(record.UpdatedAt.UTC()))
	}
	if err := inBatches(builders, func(batch []*ent.RuleCreate) error { return i.orm.Rule.CreateBulk(batch...).Exec(ctx) }); err != nil {
		return fmt.Errorf("the rules: %w", err)
	}
	i.imported.Counts.Rules = len(builders)
	return nil
}

// workpods writes the workpods, their tags and their lines in order.
func (i *archiveImport) workpods(ctx context.Context) error {
	builders := make([]*ent.WorkpodCreate, 0, len(i.archive.Workpods))
	for _, record := range i.archive.Workpods {
		builder := i.orm.Workpod.Create().SetUUID(i.as(record.UUID)).SetUserID(i.userID).SetName(record.Name).SetIcon(record.Icon).
			SetWorkpodState(record.State).SetWorkpodSource(record.Source).SetCreatedAt(record.CreatedAt.UTC()).SetUpdatedAt(record.UpdatedAt.UTC()).
			SetNillableLastDocumentChangeAt(utcOf(record.ChangedAt)).SetNillableDeletedAt(utcOf(record.DeletedAt))
		if record.Color != "" {
			builder.SetColor(record.Color)
		}
		builders = append(builders, builder)
	}
	if err := inBatches(builders, func(batch []*ent.WorkpodCreate) error { return i.orm.Workpod.CreateBulk(batch...).Exec(ctx) }); err != nil {
		return fmt.Errorf("the workpods: %w", err)
	}
	rows, err := i.orm.Workpod.Query().Where(workpod.UserID(i.userID)).Select(workpod.FieldID, workpod.FieldUUID).All(ctx)
	if err != nil {
		return fmt.Errorf("the workpods: %w", err)
	}
	i.workpodRows = make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		i.workpodRows[row.UUID] = row.ID
	}
	var (
		tagged []*ent.WorkpodToTagCreate
		lines  []*ent.DocumentToWorkpodCreate
	)
	for _, record := range i.archive.Workpods {
		row := i.workpodRows[i.as(record.UUID)]
		for _, place := range record.Tags {
			tagged = append(tagged, i.orm.WorkpodToTag.Create().SetWorkpodID(row).SetTagID(i.tagRows[i.as(place.UUID)]).SetOrder(place.Order))
		}
		order := 0
		for _, line := range record.Lines {
			held := line.Document
			if line.Header != nil {
				held = &line.Header.UUID
			}
			if documentRow, written := i.documentRows[i.as(*held)]; written {
				lines = append(lines, i.orm.DocumentToWorkpod.Create().SetDocumentID(documentRow).SetWorkpodID(row).SetOrder(order))
				order++
			}
		}
	}
	if err := inBatches(tagged, func(batch []*ent.WorkpodToTagCreate) error { return i.orm.WorkpodToTag.CreateBulk(batch...).Exec(ctx) }); err != nil {
		return fmt.Errorf("the workpods' tags: %w", err)
	}
	if err := inBatches(lines, func(batch []*ent.DocumentToWorkpodCreate) error {
		return i.orm.DocumentToWorkpod.CreateBulk(batch...).Exec(ctx)
	}); err != nil {
		return fmt.Errorf("the workpods' lines: %w", err)
	}
	i.imported.Counts.Workpods = len(builders)
	return nil
}

// workspaces writes the workspaces and their cards.
func (i *archiveImport) workspaces(ctx context.Context) error {
	builders := make([]*ent.WorkspaceCreate, 0, len(i.archive.Workspaces))
	for _, record := range i.archive.Workspaces {
		builder := i.orm.Workspace.Create().SetUUID(i.as(record.UUID)).SetUserID(i.userID).SetName(record.Name).SetIcon(record.Icon).SetOrder(record.Order).
			SetWorkspaceState(record.State).SetWorkspaceSource(record.Source).SetCreatedAt(record.CreatedAt.UTC()).SetUpdatedAt(record.UpdatedAt.UTC()).
			SetNillableDeletedAt(utcOf(record.DeletedAt))
		if record.Color != "" {
			builder.SetColor(record.Color)
		}
		builders = append(builders, builder)
	}
	if err := inBatches(builders, func(batch []*ent.WorkspaceCreate) error { return i.orm.Workspace.CreateBulk(batch...).Exec(ctx) }); err != nil {
		return fmt.Errorf("the workspaces: %w", err)
	}
	rows, err := i.orm.Workspace.Query().Where(workspace.UserID(i.userID)).Select(workspace.FieldID, workspace.FieldUUID).All(ctx)
	if err != nil {
		return fmt.Errorf("the workspaces: %w", err)
	}
	i.workspaceRows = make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		i.workspaceRows[row.UUID] = row.ID
	}
	var cards []*ent.WorkpodToWorkspaceCreate
	for _, record := range i.archive.Workspaces {
		for _, card := range record.Cards {
			builder := i.orm.WorkpodToWorkspace.Create().SetWorkspaceID(i.workspaceRows[i.as(record.UUID)]).SetWorkpodID(i.workpodRows[i.as(card.Workpod)]).
				SetWorkpodSize(card.Size).SetDocumentLimit(card.Limit).SetOrder(card.Order)
			if card.Color != "" {
				builder.SetColor(card.Color)
			}
			cards = append(cards, builder)
		}
	}
	if err := inBatches(cards, func(batch []*ent.WorkpodToWorkspaceCreate) error {
		return i.orm.WorkpodToWorkspace.CreateBulk(batch...).Exec(ctx)
	}); err != nil {
		return fmt.Errorf("the workspaces' cards: %w", err)
	}
	i.imported.Counts.Workspaces = len(builders)
	return nil
}

func (i *archiveImport) pins(ctx context.Context) error {
	kinds := map[domain.PinType]map[uuid.UUID]int{
		domain.PinTypeLink: i.documentRows, domain.PinTypeNote: i.documentRows, domain.PinTypeCatalog: i.catalogRows,
		domain.PinTypeWorkspace: i.workspaceRows, domain.PinTypeWorkpod: i.workpodRows,
	}
	builders := make([]*ent.PinCreate, 0, len(i.archive.Pins))
	for _, record := range i.archive.Pins {
		object, written := kinds[record.Type][i.as(record.Object)]
		if !written {
			continue // the pin of a reported link
		}
		builders = append(builders, i.orm.Pin.Create().SetUUID(i.as(record.UUID)).SetUserID(i.userID).SetPinType(record.Type).SetPinTarget(record.Target).
			SetObjectID(object).SetCreatedAt(record.CreatedAt.UTC()).SetUpdatedAt(record.CreatedAt.UTC()))
	}
	if err := inBatches(builders, func(batch []*ent.PinCreate) error { return i.orm.Pin.CreateBulk(batch...).Exec(ctx) }); err != nil {
		return fmt.Errorf("the pins: %w", err)
	}
	i.imported.Counts.Pins = len(builders)
	return nil
}

// settings writes what the account chose: the Dashboard's groups, the appearance, the two services'
// switches. No key and no path of one computer is among them, and what the account has of those stays.
func (i *archiveImport) settings(ctx context.Context) error {
	chosen := i.archive.Settings
	if len(chosen.Dashboard) == len(domain.PinTypes) {
		groups := make([]domain.DashboardGroup, 0, len(chosen.Dashboard))
		for _, group := range chosen.Dashboard {
			groups = append(groups, domain.DashboardGroup(group))
		}
		if err := saveDashboard(ctx, i.orm, i.userID, groups); err != nil {
			return err
		}
	}
	look, err := i.orm.UserAppearance.Query().Where(userappearance.UserID(i.userID)).Only(ctx)
	if ent.IsNotFound(err) {
		look, err = i.orm.UserAppearance.Create().SetUserID(i.userID).Save(ctx)
	}
	if err != nil {
		return fmt.Errorf("the appearance: %w", err)
	}
	update := i.orm.UserAppearance.UpdateOne(look).SetAccentColor(chosen.Appearance.AccentColor).SetFontInterface(chosen.Appearance.FontInterface).
		SetFontText(chosen.Appearance.FontText).SetFontMonospace(chosen.Appearance.FontMonospace).SetSnippets(append([]string{}, chosen.Appearance.Snippets...))
	if chosen.Appearance.Mode != "" {
		update.SetMode(chosen.Appearance.Mode)
	}
	if chosen.Appearance.Theme != "" {
		update.SetTheme(chosen.Appearance.Theme)
	}
	if chosen.Appearance.IconPack != "" {
		update.SetIconPack(chosen.Appearance.IconPack)
	}
	if chosen.Appearance.FontSize == 0 {
		update.ClearFontSize()
	} else {
		update.SetFontSize(chosen.Appearance.FontSize)
	}
	if chosen.Appearance.NoteWidth == "" {
		update.ClearNoteWidth()
	} else {
		update.SetNoteWidth(chosen.Appearance.NoteWidth)
	}
	if chosen.Appearance.NoteSpacing == "" {
		update.ClearNoteSpacing()
	} else {
		update.SetNoteSpacing(chosen.Appearance.NoteSpacing)
	}
	if chosen.Appearance.NoteHeadings == "" {
		update.ClearNoteHeadings()
	} else {
		update.SetNoteHeadings(chosen.Appearance.NoteHeadings)
	}
	if chosen.Appearance.NoteCode == "" {
		update.ClearNoteCode()
	} else {
		update.SetNoteCode(chosen.Appearance.NoteCode)
	}
	if err := update.Exec(ctx); err != nil {
		return fmt.Errorf("the appearance: %w", err)
	}
	setting, err := i.orm.UserSetting.Query().Where(usersetting.UserID(i.userID)).Only(ctx)
	if ent.IsNotFound(err) {
		setting, err = i.orm.UserSetting.Create().SetUserID(i.userID).Save(ctx)
	}
	if err != nil {
		return fmt.Errorf("the services' switches: %w", err)
	}
	if err := i.orm.UserSetting.UpdateOne(setting).SetUseIconService(chosen.Services.UseIconService).SetCheckUpdates(chosen.Services.CheckUpdates).Exec(ctx); err != nil {
		return fmt.Errorf("the services' switches: %w", err)
	}
	return nil
}

// icons keeps each icon it was given for a site that has none: a site's icon is every account's, so one
// that stands is never replaced from an archive.
func (i *archiveImport) icons(ctx context.Context) error {
	sites := NewSiteRepository(i.orm)
	for _, icon := range i.options.Icons {
		has, err := sites.HasIcon(ctx, icon.Site)
		if err != nil {
			return err
		}
		if has {
			continue
		}
		if err := sites.SaveIcon(ctx, icon.Site, icon.Extension, icon.ContentType, icon.Data); err != nil {
			return err
		}
		i.imported.Counts.SiteIcons++
	}
	return nil
}

// finish ends the account's first run, and names the sites of the links written that have no icon.
func (i *archiveImport) finish(ctx context.Context) error {
	changed, err := i.orm.User.Update().Where(user.ID(i.userID)).SetIsFirstLogin(false).Save(ctx)
	if err != nil || changed != 1 {
		return fmt.Errorf("ending the first run: found %d users: %w", changed, err)
	}
	var sites []string
	for _, record := range i.archive.Links {
		if site := domain.SiteOf(record.URL); site != "" && record.State != domain.DocumentStateDeleted && !i.options.Reported[record.UUID] {
			sites = append(sites, site)
		}
	}
	slices.Sort(sites)
	sites = slices.Compact(sites)
	withIcon := map[string]uuid.UUID{}
	for batch := range slices.Chunk(sites, archiveBatch) {
		found, err := NewSiteRepository(i.orm).IconsOf(ctx, batch)
		if err != nil {
			return err
		}
		maps.Copy(withIcon, found)
	}
	for _, site := range sites {
		if _, has := withIcon[site]; !has {
			i.imported.Sites = append(i.imported.Sites, site)
		}
	}
	return nil
}

// utcOf returns the time in UTC, or nil where there is none.
func utcOf(at *time.Time) *time.Time {
	if at == nil {
		return nil
	}
	utc := at.UTC()
	return &utc
}
