package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/mikestefanello/backlite"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

// Transfer previews and applies portable content in one database transaction.
type Transfer struct {
	orm      *ent.Client
	db       *sql.DB
	security *LinkSecurity
	queue    *backlite.Client
}

// NewTransfer returns the content importer on the container's existing stores and queue.
func NewTransfer(c *Container) *Transfer {
	return &Transfer{orm: c.ORM, db: c.Database.DB, security: c.LinkSecurity, queue: c.Tasks.Client}
}

type importCatalog struct {
	path []string
	item domain.TransferCatalog
}
type importDocument struct {
	item    domain.TransferDocument
	path    []string
	workpod bool
}
type importRecords struct {
	catalogs  []importCatalog
	documents []importDocument
}

func flattenImport(file domain.ImportFile) importRecords {
	records := importRecords{}
	for _, path := range file.CatalogPaths {
		for i, name := range path {
			records.catalogs = append(records.catalogs, importCatalog{path: path[:i+1], item: domain.TransferCatalog{Name: name, Color: domain.ColorGray}})
		}
	}
	var tree func([]domain.TransferCatalog, []string)
	tree = func(items []domain.TransferCatalog, parent []string) {
		for _, item := range items {
			path := append(append([]string{}, parent...), item.Name)
			records.catalogs = append(records.catalogs, importCatalog{path: path, item: item})
			for _, doc := range item.Documents {
				records.documents = append(records.documents, importDocument{item: doc, path: path})
			}
			tree(item.Subcatalogs, path)
		}
	}
	tree(file.Catalogs, nil)
	for _, item := range file.Documents {
		path := item.CatalogPath
		for i := range path {
			records.catalogs = append(records.catalogs, importCatalog{path: path[:i+1], item: domain.TransferCatalog{Name: path[i], Color: domain.ColorGray}})
		}
		records.documents = append(records.documents, importDocument{item: item, path: path})
	}
	if file.Workpod != nil {
		for _, item := range file.Workpod.Documents {
			records.documents = append(records.documents, importDocument{item: item, workpod: true})
		}
	}
	return records
}

func importPath(path []string) string { return strings.Join(path, "\x00") }

type importLibrary struct {
	catalogs  map[string]uuid.UUID
	tags      map[string]uuid.UUID
	addresses map[string]uuid.UUID
	notes     map[string]uuid.UUID
	rules     map[string]bool
}

func readImportLibrary(ctx context.Context, orm *ent.Client, userID int, records importRecords) (importLibrary, error) {
	library := importLibrary{notes: map[string]uuid.UUID{}, catalogs: map[string]uuid.UUID{}, tags: map[string]uuid.UUID{}, rules: map[string]bool{}}
	catalogs, err := orm.Catalog.Query().Where(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive)).Order(ent.Asc(catalog.FieldLevel), ent.Asc(catalog.FieldID)).All(ctx)
	if err != nil {
		return library, fmt.Errorf("reading import catalogs: %w", err)
	}
	paths := map[int][]string{}
	for _, row := range catalogs {
		var parent []string
		if row.ParentCatalogID != nil {
			parent = paths[*row.ParentCatalogID]
		}
		path := append(append([]string{}, parent...), row.Name)
		paths[row.ID] = path
		library.catalogs[importPath(path)] = row.UUID
	}
	tags, err := repository.NewTagRepository(orm).ListTags(ctx, userID)
	if err != nil {
		return library, err
	}
	for _, tag := range tags {
		library.tags[transferTagKey(tag.Name)] = tag.UUID
	}
	rules, err := repository.NewRuleRepository(orm).ListRules(ctx, userID)
	if err != nil {
		return library, err
	}
	for _, rule := range rules {
		if rule.RuleType == domain.RuleTypeCatalog {
			library.rules[importPath(paths[rule.ObjectID])+"\x01"+domain.NormalizePattern(rule.MatchPattern)] = true
		}
	}
	addresses := make([]string, 0, len(records.documents))
	for _, row := range records.documents {
		if row.item.Type == domain.DocumentTypeLink && row.item.Refusal == "" {
			addresses = append(addresses, row.item.URL)
		}
	}
	library.addresses, err = repository.NewTransferRepository(orm).SavedAddresses(ctx, userID, addresses)
	return library, err
}

// Preview reads the live library and computes counts without opening a write transaction or queueing work.
func (s *Transfer) Preview(ctx context.Context, userID int, file domain.ImportFile) (domain.ImportPlan, error) {
	if err := prepareImport(&file); err != nil {
		return domain.ImportPlan{}, err
	}
	records := flattenImport(file)
	library, err := readImportLibrary(ctx, s.orm, userID, records)
	if err != nil {
		return domain.ImportPlan{}, err
	}
	return planImport(file, records, library), nil
}

func planImport(file domain.ImportFile, records importRecords, library importLibrary) domain.ImportPlan {
	plan := domain.ImportPlan{Kind: file.Kind}
	for _, entry := range records.catalogs {
		path := importPath(entry.path)
		plan.Truncated += entry.item.Truncated
		if _, ok := library.catalogs[path]; !ok {
			plan.Catalogs++
			library.catalogs[path] = uuid.Nil
			addImportRow(&plan, domain.ImportRow{Title: strings.Join(entry.path, " / "), Status: "New catalog"})
		}
		for _, rule := range entry.item.Rules {
			key := path + "\x01" + domain.NormalizePattern(rule.MatchPattern)
			if !library.rules[key] {
				plan.Rules++
				library.rules[key] = true
			}
		}
		for _, tag := range entry.item.Tags {
			planTag(&plan, library.tags, tag)
		}
	}
	if file.Workpod != nil {
		plan.Workpods = 1
		plan.Truncated += file.Workpod.Truncated
		addImportRow(&plan, domain.ImportRow{Title: file.Workpod.Name, Status: "New workpod"})
	}
	for _, entry := range records.documents {
		row := entry.item
		status := "New"
		reason := row.Refusal
		plan.Truncated += row.Truncated
		if reason != "" {
			status = "Refused"
			plan.Refused++
		} else {
			if row.Type == domain.DocumentTypeLink {
				if _, ok := library.addresses[row.URL]; ok {
					plan.Existing++
					status = "Already saved"
				} else {
					plan.New++
					library.addresses[row.URL] = uuid.Nil
				}
			} else if row.Type == domain.DocumentTypeNote && row.NoteID != "" && hasImportedNote(library.notes, row.NoteID) {
				plan.Existing++
				status = "Already in this file"
			} else {
				plan.New++
				if row.Type == domain.DocumentTypeNote {
					plan.Notes++
					if row.NoteID != "" {
						library.notes[row.NoteID] = uuid.Nil
					}
				}
			}
			for _, tag := range row.Tags {
				planTag(&plan, library.tags, tag)
			}
		}
		title := row.Title
		if title == "" {
			title = row.URL
		}
		addImportRow(&plan, domain.ImportRow{Title: title, Status: status, Reason: reason})
	}
	return plan
}

func hasImportedNote(notes map[string]uuid.UUID, id string) bool {
	_, exists := notes[id]
	return exists
}

func planTag(plan *domain.ImportPlan, tags map[string]uuid.UUID, name string) {
	if name == "" {
		return
	}
	key := transferTagKey(name)
	if _, ok := tags[key]; !ok {
		plan.Tags++
		tags[key] = uuid.Nil
	}
}

// Import checks new addresses before taking the write lock, then commits every object, membership,
// filing rule and queued fetch together. Any failed write leaves the library and queue unchanged.
func (s *Transfer) Import(ctx context.Context, userID int, file domain.ImportFile) (result domain.ImportResult, err error) {
	if err = prepareImport(&file); err != nil {
		return result, err
	}
	records := flattenImport(file)
	before, err := readImportLibrary(ctx, s.orm, userID, records)
	if err != nil {
		return result, err
	}
	addresses := []string{}
	seen := map[string]bool{}
	for _, entry := range records.documents {
		row := entry.item
		if row.Type == domain.DocumentTypeLink && row.Refusal == "" && !seen[row.URL] {
			seen[row.URL] = true
			if _, ok := before.addresses[row.URL]; !ok {
				addresses = append(addresses, row.URL)
			}
		}
	}
	checks, checkErr := s.security.CheckMany(ctx, userID, addresses)
	result.Unchecked = checkErr != nil
	for i := range records.documents {
		row := &records.documents[i].item
		if checks[row.URL].Reported {
			row.Refusal = "The security check reported this address"
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return result, fmt.Errorf("starting content import: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, fmt.Errorf("rolling back content import: %w", rollbackErr))
		}
	}()
	orm := ent.NewClient(ent.Driver(&linkSaveDriver{entsql.NewDriver(dialect.SQLite, entsql.Conn{ExecQuerier: tx})}))
	library, err := readImportLibrary(ctx, orm, userID, records)
	if err != nil {
		return result, err
	}
	// The counting pass owns copies: the real lookup maps must retain only stored identities.
	counting, err := readImportLibrary(ctx, orm, userID, records)
	if err != nil {
		return result, err
	}
	result.ImportPlan = planImport(file, records, counting)
	run := importRun{orm: orm, userID: userID, library: library, checks: checks, tx: tx, queue: s.queue, sites: map[string]bool{}, placed: map[int]bool{}}
	if err = run.catalogs(ctx, records.catalogs); err != nil {
		return result, err
	}
	if file.Workpod != nil {
		pod, createErr := repository.NewWorkpodRepository(orm).CreateWorkpod(ctx, userID, domain.WorkpodParams{Name: file.Workpod.Name, Color: file.Workpod.Color})
		if createErr != nil {
			return result, createErr
		}
		if _, err = pod.Update().SetIcon(file.Workpod.Icon).Save(ctx); err != nil {
			return result, fmt.Errorf("setting imported workpod icon: %w", err)
		}
		run.pod = pod.UUID
	}
	for _, entry := range records.documents {
		if err = run.document(ctx, entry); err != nil {
			return result, err
		}
	}
	if err = tx.Commit(); err != nil {
		return result, fmt.Errorf("committing content import: %w", err)
	}
	s.queue.Notify()
	return result, nil
}

type importRun struct {
	orm     *ent.Client
	userID  int
	library importLibrary
	checks  map[string]LinkCheck
	tx      *sql.Tx
	queue   *backlite.Client
	pod     uuid.UUID
	sites   map[string]bool
	placed  map[int]bool
}

func (r *importRun) tags(ctx context.Context, names []string) ([]uuid.UUID, error) {
	ids := []uuid.UUID{}
	for _, name := range names {
		if name == "" {
			continue
		}
		key := transferTagKey(name)
		id, ok := r.library.tags[key]
		if !ok {
			tag, err := repository.NewTagRepository(r.orm).CreateTag(ctx, r.userID, domain.TagParams{Name: name, Color: domain.ColorGray})
			if err != nil {
				return nil, err
			}
			id = tag.UUID
			r.library.tags[key] = id
		}
		if !containsTransferID(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func containsTransferID(ids []uuid.UUID, id uuid.UUID) bool {
	return slices.Contains(ids, id)
}

func (r *importRun) catalogs(ctx context.Context, entries []importCatalog) error {
	for _, entry := range entries {
		path := importPath(entry.path)
		id, ok := r.library.catalogs[path]
		if !ok {
			parent := uuid.Nil
			if len(entry.path) > 1 {
				parent = r.library.catalogs[importPath(entry.path[:len(entry.path)-1])]
			}
			created, err := repository.NewCatalogRepository(r.orm).CreateCatalog(ctx, r.userID, domain.CatalogParams{Name: entry.item.Name, Color: entry.item.Color, Icon: entry.item.Icon, Parent: parent})
			if err != nil {
				return err
			}
			id = created.UUID
			r.library.catalogs[path] = id
			if _, err = r.orm.Catalog.UpdateOneID(created.ID).SetCatalogSource(domain.CatalogSourceImport).Save(ctx); err != nil {
				return fmt.Errorf("setting imported catalog source: %w", err)
			}
		}
		tags, err := r.tags(ctx, entry.item.Tags)
		if err != nil {
			return err
		}
		if len(tags) > 0 {
			current, err := repository.NewCatalogRepository(r.orm).GetCatalogByUUID(ctx, r.userID, id)
			if err != nil {
				return err
			}
			for _, link := range current.Edges.TagLinks {
				tag, err := r.orm.Tag.Get(ctx, link.TagID)
				if err != nil {
					return fmt.Errorf("reading catalog tag: %w", err)
				}
				if !containsTransferID(tags, tag.UUID) {
					tags = append(tags, tag.UUID)
				}
			}
			if err = repository.NewCatalogRepository(r.orm).SetCatalogTags(ctx, r.userID, id, tags); err != nil {
				return err
			}
		}
		for _, rule := range entry.item.Rules {
			key := path + "\x01" + domain.NormalizePattern(rule.MatchPattern)
			if r.library.rules[key] {
				continue
			}
			created, err := repository.NewRuleRepository(r.orm).CreateRule(ctx, r.userID, domain.RuleParams{Pattern: rule.MatchPattern, Target: domain.RuleTarget{Kind: domain.RuleTypeCatalog, UUID: id}})
			if err != nil {
				return err
			}
			if _, err = created.Update().SetMatchType(rule.MatchType).SetIsActive(rule.IsActive).Save(ctx); err != nil {
				return fmt.Errorf("keeping imported rule: %w", err)
			}
			r.library.rules[key] = true
		}
	}
	return nil
}

func (r *importRun) document(ctx context.Context, entry importDocument) error {
	row := entry.item
	if row.Refusal != "" {
		return nil
	}
	var doc *ent.Document
	var err error
	id, exists := r.library.addresses[row.URL]
	if row.Type == domain.DocumentTypeLink && exists {
		doc, err = repository.NewDocumentRepository(r.orm).GetDocumentByUUID(ctx, r.userID, id, domain.DocumentTypeLink)
		if err != nil {
			return err
		}
	} else if row.Type == domain.DocumentTypeNote && row.NoteID != "" && hasImportedNote(r.library.notes, row.NoteID) {
		doc, err = repository.NewDocumentRepository(r.orm).GetDocumentByUUID(ctx, r.userID, r.library.notes[row.NoteID], domain.DocumentTypeNote)
		if err != nil {
			return err
		}
	} else if row.Type == domain.DocumentTypeHeader {
		_, err = repository.NewWorkpodRepository(r.orm).AddHeader(ctx, r.userID, r.pod, domain.HeaderParams{Title: row.Title, Description: row.Description})
		return err
	} else {
		builder := r.orm.Document.Create().SetUserID(r.userID).SetDocumentType(row.Type).SetDocumentSource(domain.DocumentSourceImport).SetTitle(row.Title).SetDescription(row.Description).SetContent(row.Content)
		if !row.CreatedAt.IsZero() {
			builder.SetCreatedAt(row.CreatedAt)
		}
		if !row.UpdatedAt.IsZero() {
			builder.SetUpdatedAt(row.UpdatedAt)
		}
		if row.Type == domain.DocumentTypeLink {
			builder.SetURL(row.URL).SetDomain(row.Domain).SetIsTrusted(r.checks[row.URL].Trusted).SetHasDocumentChanged(row.Title != "")
			if row.Title == "" {
				builder.SetDocumentState(domain.DocumentStateProcessing)
			}
		}
		doc, err = builder.Save(ctx)
		if err != nil {
			return fmt.Errorf("creating imported document: %w", err)
		}
		if row.Type == domain.DocumentTypeNote && row.NoteID != "" {
			r.library.notes[row.NoteID] = doc.UUID
		}
		if row.Type == domain.DocumentTypeLink {
			r.library.addresses[row.URL] = doc.UUID
			rules := &Rules{rules: repository.NewRuleRepository(r.orm), documents: repository.NewDocumentRepository(r.orm), catalogs: repository.NewCatalogRepository(r.orm), tags: repository.NewTagRepository(r.orm)}
			if err = rules.Apply(ctx, r.userID, doc); err != nil {
				return err
			}
			if row.Title == "" {
				if _, err = r.queue.Add(linkFetch{UserID: r.userID, UUID: doc.UUID}).Ctx(ctx).Tx(r.tx).Save(); err != nil {
					return fmt.Errorf("queueing imported link: %w", err)
				}
			}
			if !r.sites[row.Domain] {
				if _, err = r.queue.Add(siteIconTask{UserID: r.userID, Site: row.Domain}).Ctx(ctx).Tx(r.tx).Save(); err != nil {
					return fmt.Errorf("queueing imported site icon: %w", err)
				}
				r.sites[row.Domain] = true
			}
		}
	}
	if err = r.memberships(ctx, doc, row, entry.path); err != nil {
		return err
	}
	if entry.workpod {
		// Repeated addresses in a file reuse one document and occupy its first position in a workpod.
		if !r.placed[doc.ID] {
			if err := repository.NewWorkpodRepository(r.orm).AddDocuments(ctx, r.userID, r.pod, []uuid.UUID{doc.UUID}); err != nil {
				return err
			}
			r.placed[doc.ID] = true
		}
	}
	return nil
}

// memberships adds the file's tags and catalog without dropping any existing memberships.
func (r *importRun) memberships(ctx context.Context, doc *ent.Document, row domain.TransferDocument, path []string) error {
	tags, err := r.tags(ctx, row.Tags)
	if err != nil {
		return err
	}
	if len(tags) > 0 {
		existing, err := repository.NewTagRepository(r.orm).ListTagsOfDocument(ctx, r.userID, doc.UUID)
		if err != nil {
			return err
		}
		for _, tag := range existing {
			if !containsTransferID(tags, tag.UUID) {
				tags = append(tags, tag.UUID)
			}
		}
		if err = repository.NewTagRepository(r.orm).SetDocumentTags(ctx, r.userID, doc.UUID, tags); err != nil {
			return err
		}
	}
	if len(path) > 0 {
		if err = repository.NewCatalogRepository(r.orm).AddDocuments(ctx, r.userID, r.library.catalogs[importPath(path)], []uuid.UUID{doc.UUID}); err != nil {
			return err
		}
	}
	return nil
}

func addImportRow(plan *domain.ImportPlan, row domain.ImportRow) {
	plan.RowCount++
	if len(plan.Rows) < 50 {
		plan.Rows = append(plan.Rows, row)
	}
}

// transferTagKey follows the repositories' EqualFold comparison, including sigma and long s.
func transferTagKey(name string) string {
	return strings.Map(func(r rune) rune {
		lowest := r
		for folded := unicode.SimpleFold(r); folded != r; folded = unicode.SimpleFold(folded) {
			if folded < lowest {
				lowest = folded
			}
		}
		return lowest
	}, name)
}
