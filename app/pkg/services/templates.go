package services

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// TemplateItem is one selectable catalog or tag and its site rules.
type TemplateItem struct {
	ID          string       `json:"-"`
	Name        string       `json:"name"`
	Description string       `json:"description,omitempty"`
	Color       domain.Color `json:"color"`
	Icon        string       `json:"icon"`
	Rules       []string     `json:"rules"`
}

// TemplateGroup is a catalog root or the tag collection offered in a folded creator group.
type TemplateGroup struct {
	ID          string          `json:"-"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Kind        domain.RuleType `json:"kind"`
	Color       domain.Color    `json:"color"`
	Icon        string          `json:"icon"`
	Items       []TemplateItem  `json:"items"`
}

// Templates holds startup-validated embedded templates and applies a selection as one SQL transaction.
type Templates struct {
	groups []TemplateGroup
	db     *sql.DB
}

var catalogTemplates = []string{"productivity", "entertainment", "shopping", "social", "travel", "news", "education", "software"}
var templateIcons = []string{"workspace", "video", "catalog", "users", "globe", "document", "book", "development", "tag"}

// NewTemplates reads every shipped template and refuses malformed data before the application starts.
func NewTemplates(files fs.FS, db *sql.DB) (*Templates, error) {
	s := &Templates{db: db}
	names := append(append([]string{}, catalogTemplates...), "tags")
	for _, name := range names {
		path := "templates/catalogs/" + name + ".json"
		if name == "tags" {
			path = "templates/tags.json"
		}
		body, err := fs.ReadFile(files, path)
		if err != nil {
			return nil, fmt.Errorf("reading first-run template %s: %w", name, err)
		}
		var group TemplateGroup
		if err := json.Unmarshal(body, &group); err != nil {
			return nil, fmt.Errorf("parsing first-run template %s: %w", name, err)
		}
		group.ID = name
		expected := domain.RuleTypeCatalog
		if name == "tags" {
			expected = domain.RuleTypeTag
		}
		if group.Kind != expected || strings.TrimSpace(group.Name) == "" || len(group.Name) > 100 || !group.Color.IsValid() || !slices.Contains(templateIcons, group.Icon) || len(group.Items) == 0 {
			return nil, fmt.Errorf("invalid first-run template %s", name)
		}
		for i := range group.Items {
			item := &group.Items[i]
			item.ID = name + "." + strconv.Itoa(i)
			limit := 100
			if name == "tags" {
				limit = 25
			}
			if strings.TrimSpace(item.Name) == "" || len(item.Name) > limit || len(item.Description) > 150 || !item.Color.IsValid() || !slices.Contains(templateIcons, item.Icon) {
				return nil, fmt.Errorf("invalid choice %s", item.ID)
			}
			for _, pattern := range item.Rules {
				normalized, err := domain.ValidatePattern(pattern)
				if err != nil || strings.ContainsAny(pattern, "/ \\#\t\r\n") || domain.RuleKindOf(normalized) != domain.RuleMatchTypeDomain {
					return nil, fmt.Errorf("invalid site rule in choice %s", item.ID)
				}
			}
		}
		s.groups = append(s.groups, group)
	}
	return s, nil
}

// Groups returns template groups for the requested stage, without exposing the stored slices for mutation.
func (s *Templates) Groups(tags bool) []TemplateGroup {
	var groups []TemplateGroup
	for _, group := range s.groups {
		if (group.ID == "tags") != tags {
			continue
		}
		group.Items = append([]TemplateItem{}, group.Items...)
		for i := range group.Items {
			group.Items[i].Rules = append([]string{}, group.Items[i].Rules...)
		}
		groups = append(groups, group)
	}
	return groups
}

// ValidateSelection refuses unknown choice IDs, which are never interpreted as paths or database IDs.
func (s *Templates) ValidateSelection(chosen []string) error {
	known := map[string]bool{}
	for _, g := range s.groups {
		for _, item := range g.Items {
			known[item.ID] = true
		}
	}
	if len(chosen) > len(known) {
		return domain.NewValidationError("Choose from the offered templates.")
	}
	seen := map[string]bool{}
	for _, id := range chosen {
		if !known[id] || seen[id] {
			return domain.NewValidationError("Choose each offered template at most once.")
		}
		seen[id] = true
	}
	return nil
}
