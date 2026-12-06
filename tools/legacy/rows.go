package main

import "time"

// Legacy holds the selected account’s rows from one snapshot.
type Legacy struct {
	Documents        []document
	Catalogs         []catalog
	Tags             []tag
	Rules            []rule
	Workpods         []workpod
	Workspaces       []workspace
	Pins             []pin
	DocumentCatalogs []documentCatalog
	DocumentTags     []documentTag
	CatalogTags      []catalogTag
	WorkpodTags      []workpodTag
	Lines            []line
	Cards            []card
	Dashboards       []dashboard
	Icons            []icon
}

type document struct {
	ID          int
	UUID        [16]byte
	Kind        string
	State       string
	Source      string
	URL         string
	Title       string
	Heading     string
	Description string
	Content     string
	Edited      bool
	Order       int
	CreatedAt   time.Time
	UpdatedAt   time.Time
	LastUsedAt  *time.Time
}

type catalog struct {
	ID        int
	UUID      [16]byte
	Parent    int
	Name      string
	Color     string
	Order     int
	State     string
	Source    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type tag struct {
	ID          int
	UUID        [16]byte
	Name        string
	Description string
	Color       string
	Order       int
	Source      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type rule struct {
	ID        int
	UUID      [16]byte
	Kind      string
	ObjectID  int
	MatchType string
	Pattern   string
	Active    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type workpod struct {
	ID        int
	UUID      [16]byte
	Name      string
	State     string
	Source    string
	CreatedAt time.Time
	UpdatedAt time.Time
	ChangedAt *time.Time
}

type workspace struct {
	ID        int
	UUID      [16]byte
	Name      string
	Color     string
	Order     int
	State     string
	Source    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type pin struct {
	UUID      [16]byte
	Kind      string
	Target    string
	ObjectID  int
	CreatedAt time.Time
}

type documentCatalog struct {
	DocumentID int
	CatalogID  int
	Order      int
}

type documentTag struct {
	DocumentID int
	TagID      int
	Order      int
}

type catalogTag struct {
	CatalogID int
	TagID     int
	Order     int
}

type workpodTag struct {
	WorkpodID int
	TagID     int
	Order     int
}

type line struct {
	WorkpodID  int
	DocumentID int
	Order      int
}

type card struct {
	WorkspaceID int
	WorkpodID   int
	Order       int
	Size        string
	Limit       string
	Color       string
}

type dashboard struct {
	LinkOrder        int
	LinkVisible      bool
	NoteOrder        int
	NoteVisible      bool
	CatalogOrder     int
	CatalogVisible   bool
	WorkspaceOrder   int
	WorkspaceVisible bool
	WorkpodOrder     int
	WorkpodVisible   bool
}

type icon struct {
	Site      string
	Extension string
	Data      []byte
}
