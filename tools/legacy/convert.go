package main

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Report counts emitted objects and records each reason for leaving rows behind.
type Report struct {
	Written  map[string]int
	Skipped  map[string]map[string]int
	Problems []string
}

func (r *Report) skip(kind, reason string) {
	if r.Skipped[kind] == nil {
		r.Skipped[kind] = map[string]int{}
	}
	r.Skipped[kind][reason]++
}

func (r *Report) problem(id [16]byte, reason string) {
	r.Problems = append(r.Problems, fmt.Sprintf("%x-%x-%x-%x-%x: %s", id[:4], id[4:6], id[6:8], id[8:10], id[10:], reason))
}

type objectIDs map[int][16]byte

// Convert maps a single account snapshot and validates all records before publication.
func Convert(rows Legacy, now time.Time) (*domain.Archive, Report, error) {
	r := Report{Written: map[string]int{"lines": 0, "cards": 0}, Skipped: map[string]map[string]int{}}
	a := &domain.Archive{Manifest: domain.ArchiveManifest{Format: domain.ArchiveFormat, AppVersion: "legacy-export 1", Edition: domain.EditionServer, WrittenAt: now.UTC()}}
	a.Settings.Appearance = domain.ArchiveAppearance{Mode: domain.AppearanceModeSystem, Theme: domain.DefaultTheme, IconPack: domain.DefaultIconPack}
	tags := convertTags(a, &r, rows.Tags)
	catTags, docTags, podTags, docCats := places{}, places{}, places{}, places{}
	for _, v := range rows.CatalogTags {
		catTags.add(v.CatalogID, tags, v.TagID, v.Order)
	}
	catTags.sort()
	catalogs := convertCatalogs(a, &r, rows.Catalogs, catTags)
	for _, v := range rows.DocumentCatalogs {
		docCats.add(v.DocumentID, catalogs, v.CatalogID, v.Order)
	}
	for _, v := range rows.DocumentTags {
		docTags.add(v.DocumentID, tags, v.TagID, v.Order)
	}
	for _, v := range rows.WorkpodTags {
		podTags.add(v.WorkpodID, tags, v.TagID, v.Order)
	}
	docCats.sort()
	docTags.sort()
	podTags.sort()
	docs := convertDocuments(a, &r, rows.Documents, docCats, docTags)
	convertRules(a, &r, rows.Rules, catalogs, tags)
	pods := convertWorkpods(a, &r, rows, docs, podTags)
	spaces := convertWorkspaces(a, &r, rows, pods)
	convertPins(a, &r, rows.Pins, map[string]objectIDs{"link": docs.links, "note": docs.notes, "catalog": catalogs, "workpod": pods, "workspace": spaces})
	convertIcons(a, &r, rows.Icons, docs.sites)
	for _, v := range rows.Dashboards {
		a.Settings.Dashboard = append(a.Settings.Dashboard, v.groups()...)
	}
	if err := a.Validate(); err != nil {
		r.Problems = append(r.Problems, err.Error())
		diagnoseRecords(a, &r)
	}
	if len(r.Problems) > 0 {
		return nil, r, errors.New(strings.Join(r.Problems, "\n"))
	}
	r.skip("users", "identity used only for selection")
	maps.Copy(r.Written, map[string]int{"links": len(a.Links), "notes": len(a.Notes), "tags": len(a.Tags), "catalogs": len(a.Catalogs), "rules": len(a.Rules), "workpods": len(a.Workpods), "workspaces": len(a.Workspaces), "pins": len(a.Pins), "icons": len(a.SiteIcons), "dashboards": len(rows.Dashboards), "users": 0})
	return a, r, nil
}

type places map[int][]domain.ArchivePlace

func (p places) add(owner int, ids objectIDs, target, order int) {
	if id, ok := ids[target]; ok {
		p[owner] = append(p[owner], domain.ArchivePlace{UUID: id, Order: order})
	}
}

func (p places) sort() {
	for _, list := range p {
		slices.SortStableFunc(list, func(a, b domain.ArchivePlace) int { return cmp.Compare(a.Order, b.Order) })
	}
}

func convertCatalogs(a *domain.Archive, r *Report, rows []catalog, tags places) objectIDs {
	all := map[int]catalog{}
	for _, c := range rows {
		all[c.ID] = c
	}
	ids := objectIDs{}
	for _, c := range rows {
		visited := map[int]bool{}
		deleted := false
		for node := c; ; {
			if node.State == "deleted" {
				deleted = true
				break
			}
			if visited[node.ID] {
				r.problem(c.UUID, "catalog parent cycle")
				break
			}
			visited[node.ID] = true
			if node.Parent == 0 {
				break
			}
			next, ok := all[node.Parent]
			if !ok {
				r.problem(c.UUID, "missing catalog parent")
				break
			}
			node = next
		}
		if deleted {
			r.skip("catalogs", "deleted catalog or ancestor")
			continue
		}
		if len(visited) > 5 {
			r.problem(c.UUID, "catalog exceeds five levels")
		}
		ids[c.ID] = c.UUID
		item := domain.ArchiveCatalog{UUID: c.UUID, Name: c.Name, Color: domain.Color(c.Color), Order: c.Order, State: domain.CatalogState(c.State), Source: domain.CatalogSource(c.Source), CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt, Tags: tags[c.ID]}
		if c.Parent != 0 {
			parent := all[c.Parent]
			item.Parent = new(domain.ArchivePlace{UUID: parent.UUID}.UUID)
		}
		a.Catalogs = append(a.Catalogs, item)
	}
	return ids
}

func (v dashboard) groups() []domain.ArchiveDashboardGroup {
	type group struct {
		kind    domain.PinType
		order   int
		visible bool
	}
	list := []group{{"link", v.LinkOrder, v.LinkVisible}, {"note", v.NoteOrder, v.NoteVisible}, {"catalog", v.CatalogOrder, v.CatalogVisible}, {"workspace", v.WorkspaceOrder, v.WorkspaceVisible}, {"workpod", v.WorkpodOrder, v.WorkpodVisible}}
	slices.SortStableFunc(list, func(a, b group) int {
		return cmp.Compare(a.order, b.order)
	})
	var out []domain.ArchiveDashboardGroup
	for _, g := range list {
		out = append(out, domain.ArchiveDashboardGroup{Kind: g.kind, Visible: g.visible})
	}
	return out
}

func convertTags(a *domain.Archive, r *Report, rows []tag) objectIDs {
	tags := objectIDs{}
	for _, v := range rows {
		tags[v.ID] = v.UUID
		tag := domain.ArchiveTag{UUID: v.UUID, Name: v.Name, Description: v.Description, Color: domain.Color(v.Color), Order: v.Order, Source: domain.TagSource(v.Source), CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt}
		if !tag.Source.IsValid() || !tag.Color.IsValid() {
			r.problem(v.UUID, "unknown tag source or color")
		}
		a.Tags = append(a.Tags, tag)
	}
	return tags
}

type documents struct {
	ids, links, notes objectIDs
	headers           map[int]domain.ArchiveHeader
	sites             map[string]bool
}

func convertDocuments(a *domain.Archive, r *Report, rows []document, docCats, docTags places) documents {
	docs, links, notes := objectIDs{}, objectIDs{}, objectIDs{}
	headers := map[int]domain.ArchiveHeader{}
	sites := map[string]bool{}
	for _, v := range rows {
		if v.State == "deleted" {
			r.skip(v.Kind+"s", "deleted")
			continue
		}
		state, source := domain.DocumentState(v.State), domain.DocumentSource(v.Source)
		if state == "processing" {
			state = domain.DocumentStateActive
		}
		if source == "share_token" {
			source = domain.DocumentSourceImport
		}
		if !state.IsValid() || !source.IsValid() {
			r.problem(v.UUID, "unknown document state or source")
		}
		switch v.Kind {
		case "link":
			if len(v.Title) > 250 {
				r.problem(v.UUID, "title exceeds 250 bytes")
			}
			a.Links = append(a.Links, domain.ArchiveLink{UUID: v.UUID, URL: v.URL, Title: v.Title, Heading: v.Heading, Description: v.Description, State: state, Source: source, Edited: v.Edited, Order: v.Order, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, LastUsedAt: v.LastUsedAt, Catalogs: docCats[v.ID], Tags: docTags[v.ID]})
			docs[v.ID], links[v.ID] = v.UUID, v.UUID
			sites[domain.SiteOf(v.URL)] = true
		case "note":
			content, err := NoteMarkdown(v.Content)
			if err != nil {
				r.problem(v.UUID, "unreadable note HTML")
			} else if len(content) > 50000 {
				r.problem(v.UUID, "Markdown exceeds 50000 bytes")
			}
			a.Notes = append(a.Notes, domain.ArchiveNote{UUID: v.UUID, Title: v.Title, State: state, Source: source, Content: content, Order: v.Order, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, Catalogs: docCats[v.ID], Tags: docTags[v.ID]})
			docs[v.ID], notes[v.ID] = v.UUID, v.UUID
		case "header":
			headers[v.ID] = domain.ArchiveHeader{UUID: v.UUID, Title: v.Title, Description: v.Description, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt}
		default:
			r.problem(v.UUID, "unknown document type")
		}
	}
	return documents{docs, links, notes, headers, sites}
}

func convertRules(a *domain.Archive, r *Report, rows []rule, catalogs, tags objectIDs) {
	for _, v := range rows {
		ids := catalogs
		if v.Kind == "tag" {
			ids = tags
		} else if v.Kind != "catalog" {
			r.problem(v.UUID, "unknown rule type")
			continue
		}
		target, ok := ids[v.ObjectID]
		if !ok {
			r.skip("rules", "target left behind")
			continue
		}
		a.Rules = append(a.Rules, domain.ArchiveRule{UUID: v.UUID, Type: domain.RuleType(v.Kind), Target: target, MatchType: domain.RuleMatchType(v.MatchType), Pattern: v.Pattern, Active: v.Active, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt})
	}
}

func convertWorkpods(a *domain.Archive, r *Report, rows Legacy, docs documents, podTags places) objectIDs {
	pods := objectIDs{}
	lines := map[int][]line{}
	for _, v := range rows.Lines {
		lines[v.WorkpodID] = append(lines[v.WorkpodID], v)
	}
	usedHeaders := map[int]bool{}
	for _, v := range rows.Workpods {
		if v.State == "deleted" {
			for range lines[v.ID] {
				r.skip("lines", "workpod left behind")
			}
			r.skip("workpods", "deleted")
			continue
		}
		src := domain.WorkpodSource(v.Source)
		if src == "snapshot" {
			src = domain.WorkpodSourceDefault
		}
		pod := domain.ArchiveWorkpod{UUID: v.UUID, Name: v.Name, State: domain.WorkpodState(v.State), Source: src, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, ChangedAt: v.ChangedAt, Tags: podTags[v.ID]}
		slices.SortStableFunc(lines[v.ID], func(a, b line) int { return cmp.Compare(a.Order, b.Order) })
		for _, l := range lines[v.ID] {
			if h, ok := docs.headers[l.DocumentID]; ok {
				pod.Lines = append(pod.Lines, domain.ArchiveLine{Header: &h})
				usedHeaders[l.DocumentID] = true
			} else if id, ok := docs.ids[l.DocumentID]; ok {
				item := domain.ArchiveLine{}
				item.Document = new(domain.ArchivePlace{UUID: id}.UUID)
				pod.Lines = append(pod.Lines, item)
			} else {
				r.skip("lines", "document left behind")
			}
		}
		r.Written["lines"] += len(pod.Lines)
		pods[v.ID] = v.UUID
		a.Workpods = append(a.Workpods, pod)
	}
	for id := range docs.headers {
		if !usedHeaders[id] {
			r.skip("headers", "no live workpod")
		}
	}
	r.Written["headers"] = len(usedHeaders)
	return pods
}

func convertWorkspaces(a *domain.Archive, r *Report, rows Legacy, pods objectIDs) objectIDs {
	spaces := objectIDs{}
	cards := map[int][]card{}
	for _, v := range rows.Cards {
		cards[v.WorkspaceID] = append(cards[v.WorkspaceID], v)
	}
	for _, v := range rows.Workspaces {
		if v.State == "deleted" {
			for range cards[v.ID] {
				r.skip("cards", "workspace left behind")
			}
			r.skip("workspaces", "deleted")
			continue
		}
		space := domain.ArchiveWorkspace{UUID: v.UUID, Name: v.Name, Color: domain.Color(v.Color), Order: v.Order, State: domain.WorkspaceState(v.State), Source: domain.WorkspaceSource(v.Source), CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt}
		slices.SortStableFunc(cards[v.ID], func(a, b card) int { return cmp.Compare(a.Order, b.Order) })
		for _, c := range cards[v.ID] {
			id, ok := pods[c.WorkpodID]
			if !ok {
				r.skip("cards", "workpod left behind")
				continue
			}
			space.Cards = append(space.Cards, domain.ArchiveCard{Workpod: id, Size: domain.WorkpodSize(c.Size), Limit: domain.WorkpodDocumentLimit(c.Limit), Color: domain.Color(c.Color), Order: c.Order})
		}
		r.Written["cards"] += len(space.Cards)
		spaces[v.ID] = v.UUID
		a.Workspaces = append(a.Workspaces, space)
	}
	return spaces
}

func convertPins(a *domain.Archive, r *Report, rows []pin, targets map[string]objectIDs) {
	for _, v := range rows {
		ids, ok := targets[v.Kind]
		if !ok {
			r.problem(v.UUID, "unknown pin type")
			continue
		}
		id, ok := ids[v.ObjectID]
		if !ok {
			r.skip("pins", "target left behind")
			continue
		}
		a.Pins = append(a.Pins, domain.ArchivePin{UUID: v.UUID, Type: domain.PinType(v.Kind), Target: domain.PinTarget(v.Target), Object: id, CreatedAt: v.CreatedAt})
	}
}

func convertIcons(a *domain.Archive, r *Report, rows []icon, sites map[string]bool) {
	kept := map[string]bool{}
	for _, v := range rows {
		switch {
		case !domain.ArchiveSiteFits(v.Site):
			r.skip("icons", "invalid site name")
		case !sites[v.Site]:
			r.skip("icons", "no exported link for site")
		case !slices.Contains(domain.ArchiveIconEndings, v.Extension):
			r.skip("icons", "unsupported extension")
		case len(v.Data) == 0 || len(v.Data) > 256<<10:
			r.skip("icons", "empty or over 256 KiB")
		case kept[v.Site]:
			r.skip("icons", "site already has an icon")
		default:
			a.SiteIcons = append(a.SiteIcons, domain.ArchiveIcon{Site: v.Site, Extension: v.Extension, Data: v.Data})
			kept[v.Site] = true
		}
	}
}

// diagnoseRecords applies the app's first-error validator to each record independently.
// Reference targets here carry only valid identity fields, so a bad target does not
// hide an unrelated error in the record that refers to it. The complete graph is
// always validated first, including its catalog ancestry and uniqueness constraints.
func diagnoseRecords(a *domain.Archive, r *Report) {
	day := a.Manifest.WrittenAt
	probe := func() domain.Archive { return domain.Archive{Manifest: a.Manifest} }
	check := func(id [16]byte, p domain.Archive) {
		if err := p.Validate(); err != nil {
			r.problem(id, err.Error())
		}
	}
	names, addresses := map[string]bool{}, map[string]bool{}
	for _, v := range a.Tags {
		p := probe()
		p.Tags = []domain.ArchiveTag{v}
		check(v.UUID, p)
		name := strings.ToLower(v.Name)
		if names[name] {
			r.problem(v.UUID, "duplicate tag name")
		}
		names[name] = true
	}
	for _, v := range a.Catalogs {
		p := probe()
		supplyPlaces(&p, nil, v.Tags, day)
		v.Parent = nil // convertCatalogs checks each complete ancestry, even on a failed archive.
		p.Catalogs = []domain.ArchiveCatalog{v}
		check(v.UUID, p)
	}
	for _, v := range a.Links {
		p := probe()
		supplyPlaces(&p, v.Catalogs, v.Tags, day)
		p.Links = []domain.ArchiveLink{v}
		check(v.UUID, p)
		if addresses[v.URL] {
			r.problem(v.UUID, "duplicate live link address")
		}
		addresses[v.URL] = true
	}
	for _, v := range a.Notes {
		p := probe()
		supplyPlaces(&p, v.Catalogs, v.Tags, day)
		p.Notes = []domain.ArchiveNote{v}
		check(v.UUID, p)
	}
	for _, v := range a.Rules {
		p := probe()
		place := []domain.ArchivePlace{{UUID: v.Target}}
		if v.Type == domain.RuleTypeTag {
			supplyPlaces(&p, nil, place, day)
		} else {
			supplyPlaces(&p, place, nil, day)
		}
		p.Rules = []domain.ArchiveRule{v}
		check(v.UUID, p)
	}
	seenHeaders := map[[16]byte]bool{}
	for _, v := range a.Workpods {
		p := probe()
		supplyPlaces(&p, nil, v.Tags, day)
		lines := v.Lines
		v.Lines = nil
		p.Workpods = []domain.ArchiveWorkpod{v}
		check(v.UUID, p)
		for _, l := range lines {
			if l.Header != nil {
				id := l.Header.UUID
				if seenHeaders[id] {
					r.problem(id, "header occurs in more than one line")
				}
				seenHeaders[id] = true
				q := probe()
				q.Workpods = []domain.ArchiveWorkpod{{UUID: v.UUID, State: "active", Source: "default", CreatedAt: day, UpdatedAt: day, Lines: []domain.ArchiveLine{l}}}
				check(id, q)
			}
		}
	}
	for _, v := range a.Workspaces {
		p := probe()
		seen := map[[16]byte]bool{}
		for _, c := range v.Cards {
			if !seen[c.Workpod] {
				p.Workpods = append(p.Workpods, domain.ArchiveWorkpod{UUID: c.Workpod, State: "active", Source: "default", CreatedAt: day, UpdatedAt: day})
				seen[c.Workpod] = true
			}
		}
		p.Workspaces = []domain.ArchiveWorkspace{v}
		check(v.UUID, p)
	}
	pinned := map[string]bool{}
	for _, v := range a.Pins {
		if !v.Target.IsValid() || v.CreatedAt.IsZero() {
			r.problem(v.UUID, "invalid pin target or creation date")
		}
		key := string(v.Type) + "/" + string(v.Target) + "/" + v.Object.String()
		if pinned[key] {
			r.problem(v.UUID, "target pinned twice")
		}
		pinned[key] = true
	}
}

func supplyPlaces(p *domain.Archive, catalogs, tags []domain.ArchivePlace, day time.Time) {
	seen := map[[16]byte]bool{}
	for _, v := range catalogs {
		if !seen[v.UUID] {
			p.Catalogs = append(p.Catalogs, domain.ArchiveCatalog{UUID: v.UUID, Name: "Catalog", State: "active", Source: "default", CreatedAt: day, UpdatedAt: day})
			seen[v.UUID] = true
		}
	}
	clear(seen)
	for _, v := range tags {
		if !seen[v.UUID] {
			p.Tags = append(p.Tags, domain.ArchiveTag{UUID: v.UUID, Name: v.UUID.String(), Color: "blue", Source: "default", CreatedAt: day, UpdatedAt: day})
			seen[v.UUID] = true
		}
	}
}
