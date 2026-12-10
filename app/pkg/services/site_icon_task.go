package services

import (
	"context"

	"github.com/mikestefanello/backlite"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/tasks"
)

// siteIconTask asks for one imported site's icon, without fetching a link's page.
type siteIconTask struct {
	UserID int    `json:"user_id"`
	Site   string `json:"site"`
}

// Config gives the icon task the same bounded retries as a link's fetch.
func (siteIconTask) Config() backlite.QueueConfig {
	return backlite.QueueConfig{Retention: tasks.MonitorHistory(), Name: "site.icon", MaxAttempts: linkFetchAttempts, Timeout: linkFetchTimeout, Backoff: linkFetchBackoff}
}

// RegisterSiteIconTask registers the icon-only queue before workers start.
func RegisterSiteIconTask(queue *tasks.Service, icons *SiteIcons, settings adapter.UserSettingRepository) {
	queue.Client.Register(backlite.NewQueue(func(ctx context.Context, task siteIconTask) error {
		return ensureImportedSiteIcon(ctx, icons, settings, task)
	}))
}

func ensureImportedSiteIcon(ctx context.Context, icons *SiteIcons, settings adapter.UserSettingRepository, task siteIconTask) error {
	setting, err := settings.GetUserSetting(ctx, task.UserID)
	if err != nil {
		return err
	}
	icons.Ensure(ctx, task.Site, &Page{Address: "https://" + task.Site + "/"}, setting.UseIconService)
	return nil
}
