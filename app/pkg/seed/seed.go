// Package seed builds the deterministic development library shared by make seed and the speed test. It
// creates no fetch jobs and reads no outside site; all addresses use the reserved .invalid domain.
package seed

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Links and Notes are the size required by the library search performance contract.
const (
	Links = 10000
	Notes = 1000
)

// Populate adds the fixed library once for userID, atomically. It leaves existing data alone. UUIDs and dates
// depend only on the user and item number, so repeated runs keep the same objects rather than duplicates.
func Populate(ctx context.Context, orm *ent.Client, userID int) error {
	return populate(ctx, orm, userID, false)
}

// PopulateWithCopies seeds maximum-size Markdown copies on every seeded link, including an existing seed.
func PopulateWithCopies(ctx context.Context, orm *ent.Client, userID int) error {
	return populate(ctx, orm, userID, true)
}

func populate(ctx context.Context, orm *ent.Client, userID int, copies bool) (err error) {
	first := itemUUID(userID, 0)
	has, err := orm.Document.Query().Where(document.UserID(userID), document.UUID(first)).Exist(ctx)
	if err != nil {
		return fmt.Errorf("checking seed: %w", err)
	}
	if has {
		if copies {
			return addCopies(ctx, orm, userID)
		}
		return nil
	}
	tx, err := orm.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting seed: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	catalog, err := tx.Catalog.Create().SetUserID(userID).SetUUID(itemUUID(userID, -1)).SetName("Seed readings").SetColor(domain.ColorTeal).Save(ctx)
	if err != nil {
		return fmt.Errorf("seeding catalog: %w", err)
	}
	tag, err := tx.Tag.Create().SetUserID(userID).SetUUID(itemUUID(userID, -2)).SetName("Seed").SetColor(domain.ColorBlue).Save(ctx)
	if err != nil {
		return fmt.Errorf("seeding tag: %w", err)
	}
	for start := 0; start < Links+Notes; start += 100 {
		creates := make([]*ent.DocumentCreate, 0, 100)
		for i := start; i < min(start+100, Links+Notes); i++ {
			record := create(tx.Client(), userID, i)
			if copies && i < Links {
				record.SetContent(pageCopy(i))
			}
			creates = append(creates, record)
		}
		records, saveErr := tx.Document.CreateBulk(creates...).Save(ctx)
		if saveErr != nil {
			return fmt.Errorf("seeding documents: %w", saveErr)
		}
		for i, record := range records {
			number := start + i
			if number%2 == 0 {
				if _, err = tx.DocumentToCatalog.Create().SetDocumentID(record.ID).SetCatalogID(catalog.ID).Save(ctx); err != nil {
					return fmt.Errorf("seeding catalog membership: %w", err)
				}
			}
			if number%3 == 0 {
				if _, err = tx.DocumentToTag.Create().SetDocumentID(record.ID).SetTagID(tag.ID).Save(ctx); err != nil {
					return fmt.Errorf("seeding tag membership: %w", err)
				}
			}
		}
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("committing seed: %w", err)
	}
	return nil
}

func itemUUID(userID, index int) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(fmt.Sprintf("linkwy:seed:%d:%d", userID, index)))
}

func create(orm *ent.Client, userID, index int) *ent.DocumentCreate {
	topics := []string{"Astronomy", "Gardening", "Engineering", "History", "Mathematics", "Design", "Literature", "Physics", "Cooking", "Travel"}
	topic := topics[index%len(topics)]
	date := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(index) * time.Minute)
	record := orm.Document.Create().SetUserID(userID).SetUUID(itemUUID(userID, index)).SetTitle(fmt.Sprintf("%s guide %05d", topic, index)).SetDescription("A practical reference for " + topic).SetCreatedAt(date).SetUpdatedAt(date).SetLastUsedAt(date.Add(time.Hour))
	if index < Links {
		return record.SetDocumentType(domain.DocumentTypeLink).SetURL(fmt.Sprintf("https://seed.linkwy.invalid/%s/%05d", topic, index)).SetDomain("seed.linkwy.invalid")
	}
	return record.SetDocumentType(domain.DocumentTypeNote).SetContent("# " + topic + "\n\nObservations from the reading notebook. Literal examples: NEAR, a quote \" and an asterisk *.\n\n## Details\n\nCompare sources, record measurements, and check the reasoning before drawing a conclusion.\n")
}

// addCopies upgrades only the deterministic seed rows, preserving other links and already kept copies.
func addCopies(ctx context.Context, orm *ent.Client, userID int) (err error) {
	tx, err := orm.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting seed copies: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	for i := range Links {
		if err = tx.Document.Update().Where(document.UserID(userID), document.UUID(itemUUID(userID, i)), document.Content("")).SetContent(pageCopy(i)).Exec(ctx); err != nil {
			return fmt.Errorf("seeding page copy: %w", err)
		}
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("committing seed copies: %w", err)
	}
	return nil
}

func pageCopy(index int) string {
	var text strings.Builder
	fmt.Fprintf(&text, "# Field journal %05d\n\nCopy-only phrase: orbital spectrometer.\n\n", index)
	topics := []string{"astronomy", "gardening", "engineering", "history", "mathematics", "design", "literature", "physics", "cooking", "travel"}
	for paragraph := 0; text.Len() < domain.LinkCopyMax; paragraph++ {
		fmt.Fprintf(&text, "Observation %05d-%03d: compare %s sources, record measurements, examine evidence and explain the reasoning. The notebook keeps practical details for later reading, with links to earlier work and questions for the next experiment.\n\n", index, paragraph, topics[(index+paragraph)%len(topics)])
	}
	return text.String()[:domain.LinkCopyMax]
}
