package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/form"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const backupsPath = "/settings/import-export/backups"
const fieldBackupVersion = "backup_version"

// SettingsBackups handles the checked folder, manual backup, downloads and confirmed restore.
type SettingsBackups struct {
	transfer *Transfer
	backups  *services.Backups
	settings adapter.UserSettingRepository
	edition  domain.Edition
}

func init() { Register(new(SettingsBackups)) }

// Init takes the backup service and the account settings repository.
func (h *SettingsBackups) Init(c *services.Container) error {
	h.transfer = new(Transfer)
	if err := h.transfer.Init(c); err != nil {
		return err
	}
	h.backups, h.settings, h.edition = c.Backups, c.Repository.UserSettingRepository, c.Config.Edition
	return nil
}

// Routes returns guarded routes; edition restrictions are also enforced in handlers.
func (h *SettingsBackups) Routes() []Route {
	return []Route{
		{Method: http.MethodPost, Path: backupsPath + "/folder", Name: routenames.BackupFolder, Guard: GuardUser, Handler: h.Folder},
		{Method: http.MethodPost, Path: backupsPath + "/now", Name: routenames.BackupNow, Guard: GuardUser, Handler: h.Now},
		{Method: http.MethodGet, Path: backupsPath + "/:name", Name: routenames.BackupDownload, Guard: GuardUser, Handler: h.Download},
		{Method: http.MethodGet, Path: backupsPath + "/:name/restore", Name: routenames.BackupRestore, Guard: GuardUser, Handler: h.RestoreAsk},
		{Method: http.MethodPost, Path: backupsPath + "/:name/restore", Name: routenames.BackupRestoreConfirm, Guard: GuardUser, Handler: h.Restore},
	}
}

// Folder saves a checked desktop folder. No server request can set a filesystem path.
func (h *SettingsBackups) Folder(ctx echo.Context) error {
	if h.edition != domain.EditionDesktop {
		return domain.NewNotFoundError("backup folder")
	}
	var sent domain.BackupFolderParams
	submission, err := form.Submit(ctx, &sent)
	if err != nil || !submission.Valid() {
		return domain.NewValidationError("The backup folder could not be saved.")
	}
	if err := sent.Clean(); err != nil {
		return domain.NewValidationError("Choose an absolute backup folder path of at most 1,024 bytes.")
	}
	if err := h.backups.CheckFolder(sent.Dir); err != nil {
		return domain.NewValidationError("Choose an existing, writable backup folder outside Linkwy's data folder.")
	}
	if err := h.settings.SetBackupDir(ctx.Request().Context(), contextx.User(ctx).ID, sent.Dir); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsImportExport))
}

// Now attempts a backup and returns to the persisted status on Settings.
func (h *SettingsBackups) Now(ctx echo.Context) error {
	if err := h.backups.BackUpNow(ctx.Request().Context(), contextx.User(ctx).ID); err != nil {
		logx.Ctx(ctx).Warn("the manual backup failed", "error", err)
		// The service records the failure; Settings shows it beside the action.
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsImportExport))
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsImportExport))
}

func backupError(err error) error {
	if errors.Is(err, services.ErrBackupMissing) {
		return domain.NewNotFoundError("backup")
	}
	if errors.Is(err, domain.ErrArchive) || errors.Is(err, services.ErrArchiveNewer) {
		return domain.NewValidationError("This backup cannot be restored.", err.Error())
	}
	return domain.NewInternalError(err)
}

// Download streams only a listed archive of the signed-in server account.
func (h *SettingsBackups) Download(ctx echo.Context) error {
	if h.edition != domain.EditionServer {
		return domain.NewNotFoundError("backup")
	}
	file, err := h.backups.Open(ctx.Request().Context(), contextx.User(ctx).ID, ctx.Param("name"))
	if err != nil {
		return backupError(err)
	}
	defer file.Close()
	ctx.Response().Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", ctx.Param("name")))
	ctx.Response().Header().Set("Cache-Control", "private, no-store")
	return ctx.Stream(http.StatusOK, "application/zip", file)
}

// RestoreAsk names the backup day and counts before offering to replace the account's library.
func (h *SettingsBackups) RestoreAsk(ctx echo.Context) error {
	name := ctx.Param("name")
	archive, version, err := h.backups.Preview(ctx.Request().Context(), contextx.User(ctx).ID, name)
	if err != nil {
		return backupError(err)
	}
	day, err := domain.ParseBackupName(name)
	if err != nil {
		return domain.NewNotFoundError("backup")
	}
	text := "Everything in your library, including the Trash, is replaced by this backup."
	if h.edition == domain.EditionDesktop {
		text += " Linkwy first copies your current library into its data folder."
	}
	asked := webcomponents.NewForm(address(ctx, routenames.BackupRestoreConfirm, name), contextx.CSRFToken(ctx), "Restore this backup").
		WithHidden(fieldConfirmed, confirmedYes).WithHidden(fieldBackupVersion, version).AsDanger().WithCancel("Cancel", address(ctx, routenames.SettingsImportExport))
	section := webcomponents.NewSection("backup-restore", "Restore the backup of "+day.Format("2 January 2006")+"?").WithText(text).
		Add(webcomponents.KindKeyValue, archiveCounts(archive.Manifest.Counts)).Add(webcomponents.KindForm, asked)
	return h.transfer.render(ctx, placeView{Heading: webcomponents.NewHeading("Restore backup"), Body: []webcomponents.Part{{Kind: webcomponents.KindSection, Component: section}}}, http.StatusOK)
}

// Restore replaces the library only on explicit confirmation, after revalidating the file.
func (h *SettingsBackups) Restore(ctx echo.Context) error {
	if ctx.FormValue(fieldConfirmed) != confirmedYes {
		if _, err := h.backups.Read(ctx.Request().Context(), contextx.User(ctx).ID, ctx.Param("name")); err != nil {
			return backupError(err)
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.BackupRestore, ctx.Param("name")))
	}
	result, err := h.backups.Restore(ctx.Request().Context(), contextx.User(ctx).ID, ctx.Param("name"), ctx.FormValue(fieldBackupVersion))
	if errors.Is(err, services.ErrBackupChanged) {
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.BackupRestore, ctx.Param("name")))
	}
	if err != nil {
		return backupError(err)
	}
	return h.transfer.archiveResult(ctx, result, true, "")
}

// backupParts fills the two existing Settings columns with status, folder and the list's actions.
func (h *Transfer) backupParts(ctx echo.Context, into, out *webcomponents.Section) error {
	owner := contextx.User(ctx).ID
	files, listErr := h.backups.List(ctx.Request().Context(), owner)
	status, err := h.backups.Status(ctx.Request().Context(), owner)
	if err != nil {
		return domain.NewInternalError(err)
	}
	values := webcomponents.NewKeyValue()
	if len(files) == 0 {
		values.Add("Last backup", "No backup in this folder yet.")
	} else {
		latest := files[0]
		values.Add("Last backup", latest.WrittenAt.Local().Format("2 January 2006, 15:04")).Add("Size", fmt.Sprintf("%d bytes", latest.Size))
	}
	if !status.AttemptedAt.IsZero() {
		result := "Completed"
		if status.Error != "" {
			result = "Failed: " + status.Error
			if h.edition == domain.EditionServer {
				result = "Failed. Ask your server administrator to check the backup folder."
			}
		}
		values.Add("Last attempt", status.AttemptedAt.Local().Format("2 January 2006, 15:04")).Add("Result", result)
	}
	if listErr != nil {
		values.Add("Backup folder", "The backup folder cannot be read. Check that it is available and writable.")
	}
	out.Add(webcomponents.KindKeyValue, values)
	out.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.BackupNow), contextx.CSRFToken(ctx), "Back up now"))
	if h.edition == domain.EditionDesktop {
		setting, err := h.backupSettings.GetUserSetting(ctx.Request().Context(), owner)
		if err != nil {
			return domain.NewDatabaseError(err)
		}
		folder, err := webcomponents.NewForm(address(ctx, routenames.BackupFolder), contextx.CSRFToken(ctx), "Save backup folder").From(domain.BackupFolderParams{Dir: setting.BackupDir}, nil, nil)
		if err != nil {
			return domain.NewInternalError(err)
		}
		path := setting.BackupDir
		if path == "" {
			path = "No folder selected. Daily backups are off."
		}
		section := webcomponents.NewSection("backup-folder", "Backup folder").
			WithText("Choose a folder once. Linkwy remembers it and keeps the latest fourteen daily backups there while the app runs.").
			Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().Add("Selected folder", path)).
			Add(webcomponents.KindButton, webcomponents.NewButton("Choose folder…").WithHook("backup-folder", "The folder picker could not open. Restart Linkwy and try again.")).
			Add(webcomponents.KindForm, folder)
		if setting.BackupDir != "" {
			section.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.BackupFolder), contextx.CSRFToken(ctx), "Turn off daily backups").WithHidden("dir", ""))
		}
		out.Add(webcomponents.KindSection, section)
	} else {
		out.Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().Add("Backup folder", "Set by your server administrator."))
	}
	table := webcomponents.NewTable("Backups").AddColumn("Day").AddNumeric("Bytes").AddActions("Actions").
		WithEmpty(webcomponents.NewEmptyState("No backups yet", "Set a backup folder, then choose Back up now."))
	for _, file := range files {
		menu := webcomponents.NewMenu(contextx.CSRFToken(ctx)).AddLink("Restore…", address(ctx, routenames.BackupRestore, file.Name), "")
		if h.edition == domain.EditionServer {
			menu.AddLink("Download", address(ctx, routenames.BackupDownload, file.Name), "")
		}
		actions := webcomponents.NewDropdown(webcomponents.NewButton("Backup actions").AsSquare("ellipsis-horizontal"), menu).WithAlignEnd()
		table.AddRow(webcomponents.TextCell(file.Day.Format("2 January 2006")), webcomponents.MonoCell(fmt.Sprintf("%d", file.Size)), webcomponents.PartCell(webcomponents.KindDropdown, actions))
	}
	into.Add(webcomponents.KindTable, table)
	return nil
}
