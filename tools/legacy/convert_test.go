package main

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

func sampleID(n byte) [16]byte { return [16]byte{15: n} }
func sampleLibrary(day time.Time) Legacy {
	return Legacy{
		Documents: []document{
			{ID: 1, UUID: sampleID(1), Kind: "link", State: "processing", Source: "share_token", URL: "https://iris.example/test", Title: "Iris", Heading: "Flower", Description: "Field notes", Edited: true, Order: 8, CreatedAt: day, UpdatedAt: day, LastUsedAt: &day},
			{ID: 2, UUID: sampleID(2), Kind: "note", State: "processing", Source: "share_token", Title: "Seasons", Content: "<h2>Spring</h2><p>芽</p>", Order: 4, CreatedAt: day, UpdatedAt: day},
			{ID: 3, UUID: sampleID(3), Kind: "header", State: "active", Source: "default", Title: "Bed", Description: "East", CreatedAt: day, UpdatedAt: day},
			{ID: 4, Kind: "link", State: "deleted"}, {ID: 5, Kind: "note", State: "deleted"}, {ID: 6, Kind: "header", State: "active", Source: "default"}},
		Tags:         []tag{{ID: 7, UUID: sampleID(7), Name: "Blue", Description: "Leaf", Color: "blue", Order: 6, Source: "default", CreatedAt: day, UpdatedAt: day}},
		Catalogs:     []catalog{{ID: 8, UUID: sampleID(8), Name: "Garden", Color: "blue", Order: 2, State: "active", Source: "import", CreatedAt: day, UpdatedAt: day}, {ID: 9, UUID: sampleID(9), Parent: 8, Name: "Bed", State: "active", Source: "default", CreatedAt: day, UpdatedAt: day}, {ID: 10, State: "deleted"}, {ID: 11, Parent: 10}},
		DocumentTags: []documentTag{{1, 7, 3}, {2, 7, 2}}, DocumentCatalogs: []documentCatalog{{1, 9, 5}, {2, 8, 2}, {1, 11, 0}}, CatalogTags: []catalogTag{{9, 7, 2}},
		Rules:       []rule{{ID: 12, UUID: sampleID(12), Kind: "catalog", ObjectID: 9, MatchType: "domain", Pattern: "iris.example", Active: true, CreatedAt: day, UpdatedAt: day}, {Kind: "catalog", ObjectID: 11}},
		Workpods:    []workpod{{ID: 13, UUID: sampleID(13), Name: "Seedlings", State: "active", Source: "snapshot", CreatedAt: day, UpdatedAt: day, ChangedAt: &day}, {ID: 14, State: "deleted"}},
		WorkpodTags: []workpodTag{{13, 7, 2}}, Lines: []line{{13, 3, 1}, {13, 2, 2}, {13, 1, 3}, {13, 4, 4}},
		Workspaces: []workspace{{ID: 15, UUID: sampleID(15), Name: "Glass", Color: "teal", Order: 9, State: "active", Source: "default", CreatedAt: day, UpdatedAt: day}, {ID: 16, State: "deleted"}},
		Cards:      []card{{15, 13, 6, "full", "5", "blue"}, {15, 14, 7, "full", "5", ""}},
		Pins:       []pin{{sampleID(17), "link", "dashboard", 1, day}, {sampleID(18), "note", "dashboard", 5, day}, {sampleID(19), "workpod", "dashboard", 99, day}},
		Dashboards: []dashboard{{3, true, 1, false, 2, true, 5, false, 4, true}},
		Icons:      []icon{{"iris.example", "png", []byte("image")}, {"iris.example", "png", []byte("duplicate")}, {"iris.example", "png", make([]byte, 256<<10+1)}, {"iris.example", "svg", []byte("image")}, {"other.example", "gif", []byte("image")}},
	}
}

func TestConvert_MapsLibrary(t *testing.T) {
	day := time.Date(2026, 1, 2, 4, 0, 0, 0, time.FixedZone("invented", 3600))
	rows := sampleLibrary(day)
	a, report, err := Convert(rows, day)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	place := func(n byte, order int) []domain.ArchivePlace {
		return []domain.ArchivePlace{{UUID: sampleID(n), Order: order}}
	}
	header := domain.ArchiveHeader{UUID: sampleID(3), Title: "Bed", Description: "East", CreatedAt: day, UpdatedAt: day}
	for _, tc := range []struct {
		name      string
		got, want any
	}{
		{"manifest", a.Manifest, domain.ArchiveManifest{Format: domain.ArchiveFormat, Edition: domain.EditionServer, AppVersion: "legacy-export 1", WrittenAt: day.UTC()}},
		{"link", a.Links, []domain.ArchiveLink{{UUID: sampleID(1), URL: "https://iris.example/test", Title: "Iris", Heading: "Flower", Description: "Field notes", Edited: true, Order: 8, State: "active", Source: "import", CreatedAt: day, UpdatedAt: day, LastUsedAt: &day, Catalogs: place(9, 5), Tags: place(7, 3)}}},
		{"note", a.Notes, []domain.ArchiveNote{{UUID: sampleID(2), Title: "Seasons", Content: "## Spring\n\n芽", State: "active", Source: "import", Order: 4, CreatedAt: day, UpdatedAt: day, Catalogs: place(8, 2), Tags: place(7, 2)}}},
		{"tags", a.Tags, []domain.ArchiveTag{{UUID: sampleID(7), Name: "Blue", Description: "Leaf", Color: "blue", Order: 6, Source: "default", CreatedAt: day, UpdatedAt: day}}},
		{"catalogs", a.Catalogs, []domain.ArchiveCatalog{{UUID: sampleID(8), Name: "Garden", Color: "blue", Order: 2, State: "active", Source: "import", CreatedAt: day, UpdatedAt: day}, {UUID: sampleID(9), Parent: &place(8, 0)[0].UUID, Name: "Bed", State: "active", Source: "default", CreatedAt: day, UpdatedAt: day, Tags: place(7, 2)}}},
		{"rules", a.Rules, []domain.ArchiveRule{{UUID: sampleID(12), Type: "catalog", Target: sampleID(9), MatchType: "domain", Pattern: "iris.example", Active: true, CreatedAt: day, UpdatedAt: day}}},
		{"workpods", a.Workpods, []domain.ArchiveWorkpod{{UUID: sampleID(13), Name: "Seedlings", State: "active", Source: "default", CreatedAt: day, UpdatedAt: day, ChangedAt: &day, Tags: place(7, 2), Lines: []domain.ArchiveLine{{Header: &header}, {Document: &place(2, 0)[0].UUID}, {Document: &place(1, 0)[0].UUID}}}}},
		{"workspaces", a.Workspaces, []domain.ArchiveWorkspace{{UUID: sampleID(15), Name: "Glass", Color: "teal", Order: 9, State: "active", Source: "default", CreatedAt: day, UpdatedAt: day, Cards: []domain.ArchiveCard{{Workpod: sampleID(13), Size: "full", Limit: "5", Color: "blue", Order: 6}}}}},
		{"pins", a.Pins, []domain.ArchivePin{{UUID: sampleID(17), Type: "link", Target: "dashboard", Object: sampleID(1), CreatedAt: day}}},
		{"icons", a.SiteIcons, []domain.ArchiveIcon{{Site: "iris.example", Extension: "png", Data: []byte("image")}}},
		{"settings", a.Settings, domain.ArchiveSettings{Appearance: domain.ArchiveAppearance{Mode: "system", Theme: domain.DefaultTheme, IconPack: domain.DefaultIconPack}, Dashboard: []domain.ArchiveDashboardGroup{{Kind: "note"}, {Kind: "catalog", Visible: true}, {Kind: "link", Visible: true}, {Kind: "workpod", Visible: true}, {Kind: "workspace"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !reflect.DeepEqual(tc.got, tc.want) {
				t.Fatalf("got %#v, want %#v", tc.got, tc.want)
			}
		})
	}
	wantSkipped := map[string]int{"links": 1, "notes": 1, "headers": 1, "catalogs": 2, "rules": 1, "workpods": 1, "lines": 1, "workspaces": 1, "cards": 1, "pins": 2, "icons": 4}
	for k, n := range wantSkipped {
		sum := 0
		for reason, count := range report.Skipped[k] {
			if reason == "" {
				t.Error(k, "missing reason")
			}
			sum += count
		}
		if sum != n {
			t.Errorf("%s skipped %d, want %d", k, sum, n)
		}
	}
	var buf bytes.Buffer
	if err := domain.WriteArchive(&buf, a); err != nil {
		t.Fatal(err)
	}
	size := int64(buf.Len())
	read, err := services.ReadArchive(bytes.NewReader(buf.Bytes()), size, services.NewArchiveLimits(size))
	if err != nil {
		t.Fatal(err)
	}
	if read.Counts() != a.Counts() || read.Notes[0].Content != a.Notes[0].Content {
		t.Fatal("archive round trip changed contents")
	}
}

func TestConvert_CollectsRefusals(t *testing.T) {
	day := time.Now()
	rows := sampleLibrary(day)
	rows.Documents[0].Title = strings.Repeat("ø", 126)
	rows.Documents[0].Source = "alien"
	rows.Documents[1].Content = strings.Repeat("芽", 16667)
	rows.Documents = append(rows.Documents, document{ID: 99, UUID: sampleID(99), Kind: "note", State: "active", Source: "default", Content: "\xff"})
	rows.Tags[0].Source = "alien"
	for i := 1; i <= 4; i++ {
		c := rows.Catalogs[1]
		c.ID = 20 + i
		c.UUID = sampleID(byte(c.ID))
		c.Parent = c.ID - 1
		if i == 1 {
			c.Parent = 9
		}
		rows.Catalogs = append(rows.Catalogs, c)
	}
	a, r, err := Convert(rows, day)
	if a != nil || err == nil {
		t.Fatal("expected refusal without an archive")
	}
	for _, msg := range []string{"000000000001: title", "000000000001: unknown document", "000000000002: Markdown", "000000000063: unreadable", "000000000007: unknown tag", "000000000018: catalog exceeds"} {
		if !strings.Contains(err.Error(), msg) {
			t.Errorf("missing %s in %v", msg, r.Problems)
		}
	}
}

func TestConvert_NamesIndependentArchiveRefusals(t *testing.T) {
	day := time.Now()
	rows := sampleLibrary(day)
	rows.Documents[0].URL = "invalid"
	rows.Workspaces[0].Color = "invalid"
	rows.Rules[0].MatchType = "invalid"
	archive, _, err := Convert(rows, day)
	if archive != nil || err == nil {
		t.Fatal("expected validation failure")
	}
	for _, id := range []string{"000000000001", "00000000000f", "00000000000c"} {
		if !strings.Contains(err.Error(), id) {
			t.Error("missing refusal for", id)
		}
	}
}

func TestConvert_SharedFaviconFromSource(t *testing.T) {
	address, _ := faviconFixture(t)
	rows, err := snapshot(t.Context(), address, "iris@example.test")
	if err != nil {
		t.Fatal(err)
	}
	archive, _, err := Convert(rows, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	assertFixtureIcons(t, archive.SiteIcons)
}

func assertFixtureIcons(t *testing.T, icons []domain.ArchiveIcon) {
	t.Helper()
	want := map[string][]byte{"iris.example": {0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}, "shared.example": []byte("shared-favicon")}
	for _, icon := range icons {
		data, ok := want[icon.Site]
		if !ok || icon.Extension != "png" || !bytes.Equal(icon.Data, data) {
			t.Fatalf("unexpected or duplicate favicon for %q: %x", icon.Site, icon.Data)
		}
		delete(want, icon.Site)
	}
	if len(want) != 0 {
		t.Fatalf("missing favicons: %v", want)
	}
}
