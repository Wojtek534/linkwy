package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mikestefanello/backlite"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/tasks"
)

const (
	linkFetchQueue    = "link.fetch"
	linkFetchAttempts = 3                // tries before the address stands as the link's title
	linkFetchTimeout  = time.Minute      // one try: the page, then the site's icon
	linkFetchBackoff  = 30 * time.Second // the wait between two tries
)

// linkFetch is the task that fetches the page of one saved link.
type linkFetch struct {
	UserID int       `json:"user_id"`
	UUID   uuid.UUID `json:"uuid"`
}

// Config names the task's queue and says how often and how long it is tried.
func (linkFetch) Config() backlite.QueueConfig {
	return backlite.QueueConfig{Retention: tasks.MonitorHistory(), Name: linkFetchQueue, MaxAttempts: linkFetchAttempts, Timeout: linkFetchTimeout, Backoff: linkFetchBackoff}
}

// Links saves a link from its address and fetches its page behind the request: the check, the save, then a
// queued task that reads the page's words and the site's icon.
type Links struct {
	documents adapter.DocumentRepository
	settings  adapter.UserSettingRepository
	security  *LinkSecurity
	metadata  *Metadata
	icons     *SiteIcons
	queue     *backlite.Client
	db        *sql.DB
}

// NewLinks returns the service and registers its queue with the task service, which must not have started yet.
func NewLinks(documents adapter.DocumentRepository, settings adapter.UserSettingRepository, security *LinkSecurity, metadata *Metadata, icons *SiteIcons, queue *tasks.Service, db *sql.DB) *Links {
	s := &Links{documents: documents, settings: settings, security: security, metadata: metadata, icons: icons, queue: queue.Client, db: db}
	queue.Client.Register(backlite.NewQueue(s.fetch))
	return s
}

// Save puts an address in order, checks it and saves a link to it, whose page is then fetched in a task. It
// fails with domain.ErrAddressInvalid on what is no web address, with ErrLinkBlocked on an address the user's
// Safe Browsing check reports, and with domain.ErrLinkExists on one the user has saved already. It returns
// the committed UUID; a caller needing an ORM entity loads it separately after the save succeeds. A check that
// could not be made does not stop the save: the service that did not answer is the user's own, and optional.
func (s *Links) Save(ctx context.Context, userID int, raw string, source domain.DocumentSource) (uuid.UUID, error) {
	return s.SaveIn(ctx, userID, raw, source, domain.Filing{})
}

// SaveIn saves a link and its selected memberships together.
func (s *Links) SaveIn(ctx context.Context, userID int, raw string, source domain.DocumentSource, filing domain.Filing) (uuid.UUID, error) {
	address, err := domain.NormalizeAddress(raw)
	if err != nil {
		return uuid.Nil, err
	}
	verdict, err := s.security.Check(ctx, userID, address, trustSite(address))
	if errors.Is(err, ErrLinkBlocked) {
		return uuid.Nil, err
	}
	if err != nil {
		logx.Warn("a link was saved unchecked: its check could not be made", logx.Err(err), "user_id", userID)
	}
	return s.saveLink(ctx, userID, domain.LinkCreateParams{Address: address, Source: source, Trusted: verdict.Trusted, Filing: filing})
}

// Refetch queues the fetch again for the user's links among ids, and returns how many it queued.
func (s *Links) Refetch(ctx context.Context, userID int, ids []uuid.UUID) (int, error) {
	marked, err := s.documents.MarkProcessing(ctx, userID, ids)
	if err != nil {
		return 0, err
	}
	for _, id := range marked {
		if err := s.enqueue(ctx, userID, id); err != nil {
			return 0, err
		}
	}
	return len(marked), nil
}

// enqueue adds the task that fetches one link's page.
func (s *Links) enqueue(ctx context.Context, userID int, id uuid.UUID) error {
	if _, err := s.queue.Add(linkFetch{UserID: userID, UUID: id}).Ctx(ctx).Save(); err != nil {
		return fmt.Errorf("queueing the fetch of link %s: %w", id, err)
	}
	return nil
}

// fetch is the task's work: read the page, keep what it says, then the site's icon. A link that was deleted
// meanwhile is passed over. A page that could not be read still ends the link's wait — its address stands as
// its title — and the error sends the task to be tried again.
func (s *Links) fetch(ctx context.Context, task linkFetch) error {
	link, err := s.documents.GetDocumentByUUID(ctx, task.UserID, task.UUID, domain.DocumentTypeLink)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	page, fetchErr := s.metadata.Describe(ctx, link.URL)
	if fetchErr != nil {
		page = &Page{}
	}
	if len(page.Body) > 0 {
		address := page.Address
		if address == "" {
			address = link.URL
		}
		markdownCopy, err := pageCopy(ctx, page.Body, address, page.ContentType)
		if err != nil {
			logx.Warn("a page copy could not be extracted", logx.Err(err), "uuid", task.UUID)
		} else if markdownCopy != "" {
			if err := s.documents.SetPageCopy(ctx, task.UserID, task.UUID, markdownCopy); err != nil && !ent.IsNotFound(err) {
				return err
			}
		}
	}
	if err := s.documents.SetFetched(ctx, task.UserID, task.UUID, page.Facts); err != nil && !ent.IsNotFound(err) {
		return err
	}
	if fetchErr != nil {
		return fmt.Errorf("fetching the page of link %s: %w", task.UUID, fetchErr)
	}
	useService := false
	if setting, err := s.settings.GetUserSetting(ctx, task.UserID); err == nil {
		useService = setting.UseIconService
	}
	s.icons.Ensure(ctx, link.Domain, page, useService)
	return nil
}
