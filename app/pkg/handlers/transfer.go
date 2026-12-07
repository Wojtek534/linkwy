package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Transfer serves portable import, its preview and result, and downloads of live content.
type Transfer struct {
	backups        *services.Backups
	backupSettings adapter.UserSettingRepository
	shell          *shell
	uploads        *services.Uploads
	importer       *services.Transfer
	exports        adapter.TransferRepository
	importBytes    int64
	// archives reads and writes the Linkwy archive; database copies the library aside before the desktop
	// replaces it, into dataDir.
	archives *services.Archives
	database *services.Database
	dataDir  string
	edition  domain.Edition
}

func init() { Register(new(Transfer)) }

// Init takes the transfer services and the account-scoped export reader.
func (h *Transfer) Init(c *services.Container) error {
	h.backups, h.backupSettings = c.Backups, c.Repository.UserSettingRepository
	h.shell = newShell(c)
	h.uploads = c.Uploads
	h.importer = c.Transfer
	h.exports = repository.NewTransferRepository(c.ORM)
	h.importBytes = c.Config.Upload.ImportBytes()
	h.archives, h.database, h.dataDir, h.edition = c.Archives, c.Database, c.DataDir, c.Config.Edition
	return nil
}

// Routes returns guarded import and export routes; only the upload accepts the larger import body.
func (h *Transfer) Routes() []Route {
	routes := []Route{
		{Method: http.MethodGet, Path: "/settings/import-export", Name: routenames.SettingsImportExport, Guard: GuardUser, Handler: h.Settings},
		{Method: http.MethodGet, Path: "/import", Name: routenames.Import, Guard: GuardUser, Handler: h.Form},
		{Method: http.MethodPost, Path: "/import", Name: routenames.ImportUpload, Guard: GuardUser, Import: true, Handler: h.Upload},
		{Method: http.MethodGet, Path: "/import/:token", Name: routenames.ImportPreview, Guard: GuardUser, Handler: h.Preview},
		{Method: http.MethodPost, Path: "/import/:token", Name: routenames.ImportConfirm, Guard: GuardUser, Handler: h.Confirm},
		{Method: http.MethodPost, Path: "/import/:token/cancel", Name: routenames.ImportCancel, Guard: GuardUser, Handler: h.Cancel},
		{Method: http.MethodGet, Path: "/workpod/:uuid/export", Name: routenames.ExportWorkpod, Guard: GuardUser, Handler: h.Workpod},
		{Method: http.MethodGet, Path: "/export/archive", Name: routenames.ExportArchive, Guard: GuardUser, Handler: h.Archive},
		{Method: http.MethodGet, Path: "/import/:token/replace", Name: routenames.ImportReplace, Guard: GuardUser, Handler: h.ReplaceAsk},
		{Method: http.MethodPost, Path: "/import/:token/replace", Name: routenames.ImportReplaceConfirm, Guard: GuardUser, Handler: h.Replace},
	}
	for _, row := range []struct{ path, name, kind, format string }{
		{"/export/links.csv", routenames.ExportLinksCSV, "links", "csv"}, {"/export/links.html", routenames.ExportLinksHTML, "links", "html"}, {"/export/links.json", routenames.ExportLinksJSON, "links", "json"},
		{"/export/notes.csv", routenames.ExportNotesCSV, "notes", "csv"}, {"/export/notes.html", routenames.ExportNotesHTML, "notes", "html"}, {"/export/notes.json", routenames.ExportNotesJSON, "notes", "json"}, {"/export/notes.zip", routenames.ExportNotesZIP, "notes", "zip"}, {"/export/catalogs.json", routenames.ExportCatalogs, "catalogs", "json"},
	} {
		routes = append(routes, Route{Method: http.MethodGet, Path: row.path, Name: row.name, Guard: GuardUser, Handler: h.export(row.kind, row.format)})
	}
	return routes
}

func (h *Transfer) fileForm(ctx echo.Context, message string) *webcomponents.Form {
	field := webcomponents.NewField("file", "File").WithHelp(fmt.Sprintf("Bookmarks HTML, links or notes CSV, Linkwy JSON, Markdown notes ZIP, or a whole Linkwy archive. Up to %d MB; 10,000 items in a file of one kind.", h.importBytes>>20)).WithError(message)
	return webcomponents.NewForm(address(ctx, routenames.ImportUpload), contextx.CSRFToken(ctx), "Preview import").Add(webcomponents.KindFileUpload, webcomponents.NewFileUpload(field, ".html,.csv,.json,.zip"))
}

// Settings renders the selected In and out direction with imports, exports and daily backups.
func (h *Transfer) Settings(ctx echo.Context) error {
	into := webcomponents.NewSection("into-linkwy", "Into Linkwy").WithText("See what a file holds before adding it to your library.").Add(webcomponents.KindForm, h.fileForm(ctx, "")).Add(webcomponents.KindLink, webcomponents.NewLink("Choose catalog and tag templates", address(ctx, routenames.Start)))
	out := webcomponents.NewSection("out-of-linkwy", "Out of Linkwy").WithText("Download live items. Items in the Trash stay behind.")

	out.Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().AddControl("The archive", "Everything, the Trash with it, downloaded now as one file.",
		webcomponents.KindLink, webcomponents.NewLink("Export everything", address(ctx, routenames.ExportArchive)).AsButton()))
	exports := webcomponents.NewTable("Exports of one kind").AddColumn("Kind").AddColumn("For").AddColumn("Download")
	for _, item := range []struct{ kind, purpose, format, route string }{
		{"Links", "A spreadsheet or bookmark manager", "CSV", routenames.ExportLinksCSV},
		{"Links", "Any browser's bookmarks", "HTML", routenames.ExportLinksHTML},
		{"Links", "Linkwy, or your own script", "JSON", routenames.ExportLinksJSON},
		{"Notes", "A spreadsheet", "CSV", routenames.ExportNotesCSV},
		{"Notes", "One page to read or print", "HTML", routenames.ExportNotesHTML},
		{"Notes", "Linkwy, or your own script", "JSON", routenames.ExportNotesJSON},
		{"Notes", "One Markdown file per note", "Markdown", routenames.ExportNotesZIP},
		{"Catalogs", "The tree, its rules and items", "JSON", routenames.ExportCatalogs},
	} {
		exports.AddRow(webcomponents.TextCell(item.kind), webcomponents.TextCell(item.purpose), webcomponents.LinkCell(item.format, address(ctx, item.route)))
	}
	out.Add(webcomponents.KindTable, exports)
	out.Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().Add("Workpods", "Export a workpod from its page's Actions menu."))

	if err := h.backupParts(ctx, into, out); err != nil {
		return err
	}
	columns := webcomponents.NewColumns("transfer").AddStart(webcomponents.KindSection, into).AddEnd(webcomponents.KindSection, out)
	return h.render(ctx, placeView{Heading: webcomponents.NewHeading("Import & export"), Tabs: settingsTabs(ctx, routenames.SettingsImportExport), Body: []webcomponents.Part{{Kind: webcomponents.KindColumns, Component: columns}}}, http.StatusOK)
}

// Form shows the file field without writing or reserving an upload.
func (h *Transfer) Form(ctx echo.Context) error { return h.renderForm(ctx, "", http.StatusOK) }

func (h *Transfer) renderForm(ctx echo.Context, message string, status int) error {
	return h.render(ctx, placeView{Heading: webcomponents.NewHeading("Import"), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: h.fileForm(ctx, message)}}}, status)
}

func (h *Transfer) render(ctx echo.Context, view placeView, status int) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	return h.shell.renderStatus(ctx, lib, view, status)
}

// Upload stores the file through the signed upload store, verifies it, and leads to its account-owned preview.
func (h *Transfer) Upload(ctx echo.Context) error {
	owner := contextx.User(ctx)
	upload, err := h.uploads.KeepFile(ctx.Request(), owner.UUID, "file", h.importBytes)
	if err != nil {
		if errors.Is(err, services.ErrUploadMissing) {
			return h.renderForm(ctx, "Choose a file to preview.", http.StatusUnprocessableEntity)
		}
		if errors.Is(err, services.ErrUploadTooLarge) {
			return h.renderForm(ctx, "The file exceeds the upload limit.", http.StatusUnprocessableEntity)
		}
		return domain.NewValidationError("The file could not be uploaded.")
	}
	file, err := h.uploads.Open(owner.UUID, upload.Token)
	if err != nil {
		return domain.NewInternalError(err)
	}
	var readErr error
	if services.IsArchive(file, file.Size) {
		_, readErr = h.archives.Read(file, file.Size)
	} else {
		_, readErr = services.ReadImport(file.Ending, file, file.Size)
	}
	closeErr := file.Close()
	if readErr != nil {
		if err = h.uploads.Remove(owner.UUID, upload.Token); err != nil {
			return domain.NewInternalError(err)
		}
		return h.renderForm(ctx, readErr.Error(), http.StatusUnprocessableEntity)
	}
	if closeErr != nil {
		return domain.NewInternalError(closeErr)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.ImportPreview, upload.Token))
}

func (h *Transfer) read(ctx echo.Context, take bool) (domain.ImportFile, error) {
	owner := contextx.User(ctx)
	token := ctx.Param("token")
	var file *services.UploadFile
	var err error
	if take {
		file, err = h.uploads.Take(owner.UUID, token)
	} else {
		file, err = h.uploads.Open(owner.UUID, token)
	}
	if err != nil {
		return domain.ImportFile{}, err
	}
	defer file.Close()
	return services.ReadImport(file.Ending, file, file.Size)
}

// Preview shows counts and the first fifty records; the importer performs reads only.
func (h *Transfer) Preview(ctx echo.Context) error {
	if archive, isArchive, err := h.waitingArchive(ctx); err != nil {
		return h.uploadError(ctx, err)
	} else if isArchive {
		return h.archivePreview(ctx, archive, http.StatusOK)
	}
	file, err := h.read(ctx, false)
	if err != nil {
		return h.uploadError(ctx, err)
	}
	plan, err := h.importer.Preview(ctx.Request().Context(), contextx.User(ctx).ID, file)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	summary := webcomponents.NewSection("import-counts", "What will be added").Add(webcomponents.KindKeyValue, importCounts(plan))
	summary.Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().Add("Shown", fmt.Sprintf("First %d rows; %d further rows are not shown.", len(plan.Rows), max(0, plan.RowCount-len(plan.Rows)))))
	summary.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.ImportConfirm, ctx.Param("token")), contextx.CSRFToken(ctx), "Import"))
	summary.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.ImportCancel, ctx.Param("token")), contextx.CSRFToken(ctx), "Cancel"))
	table := webcomponents.NewTable("Import preview").AddColumn("Item").AddColumn("Status").AddColumn("Reason")
	for _, row := range plan.Rows {
		table.AddRow(webcomponents.TextCell(row.Title), webcomponents.TextCell(row.Status), webcomponents.TextCell(row.Reason))
	}
	columns := webcomponents.NewColumns("import-preview").AsWideEnd().AddStart(webcomponents.KindSection, summary).AddEnd(webcomponents.KindTable, table)
	return h.render(ctx, placeView{Heading: webcomponents.NewHeading("Preview import"), Body: []webcomponents.Part{{Kind: webcomponents.KindColumns, Component: columns}}}, http.StatusOK)
}

func importCounts(plan domain.ImportPlan) *webcomponents.KeyValue {
	values := webcomponents.NewKeyValue().Add("Kind", string(plan.Kind))
	for _, row := range []struct {
		name  string
		count int
	}{{"New", plan.New}, {"Already saved", plan.Existing}, {"Refused", plan.Refused}, {"Values shortened", plan.Truncated}, {"Catalogs", plan.Catalogs}, {"Tags", plan.Tags}, {"Rules", plan.Rules}, {"Notes", plan.Notes}, {"Workpods", plan.Workpods}} {
		values.Add(row.name, strconv.Itoa(row.count))
	}
	return values
}

// Confirm takes an upload exactly once and answers with the committed counts.
func (h *Transfer) Confirm(ctx echo.Context) error {
	if archive, isArchive, err := h.waitingArchive(ctx); err != nil {
		return h.uploadError(ctx, err)
	} else if isArchive {
		return h.archiveImport(ctx, archive, false)
	}
	file, err := h.read(ctx, true)
	if err != nil {
		return h.uploadError(ctx, err)
	}
	result, err := h.importer.Import(ctx.Request().Context(), contextx.User(ctx).ID, file)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	counts := importCounts(result.ImportPlan)
	counts.Add("Shown", fmt.Sprintf("Showing %d of %d result rows. The totals above cover the whole import.", len(result.Rows), result.RowCount))
	if result.Unchecked {
		counts.Add("Security check", "Addresses were not checked because the service could not be reached.")
	}
	table := webcomponents.NewTable("Import result").AddColumn("Item").AddColumn("Status").AddColumn("Reason")
	for _, row := range result.Rows {
		table.AddRow(webcomponents.TextCell(row.Title), webcomponents.TextCell(row.Status), webcomponents.TextCell(row.Reason))
	}
	return h.render(ctx, placeView{Heading: webcomponents.NewHeading("Import complete"), Body: []webcomponents.Part{{Kind: webcomponents.KindKeyValue, Component: counts}, {Kind: webcomponents.KindTable, Component: table}, {Kind: webcomponents.KindLink, Component: webcomponents.NewLink("Import another file", address(ctx, routenames.Import))}}}, http.StatusOK)
}

// Cancel removes the requesting user's waiting file and returns to the form.
func (h *Transfer) Cancel(ctx echo.Context) error {
	file, err := h.uploads.Open(contextx.User(ctx).UUID, ctx.Param("token"))
	if err != nil {
		return h.uploadError(ctx, err)
	}
	if err = file.Close(); err != nil {
		return domain.NewInternalError(err)
	}
	if err := h.uploads.Remove(contextx.User(ctx).UUID, ctx.Param("token")); err != nil {
		return h.uploadError(ctx, err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Import))
}

func (h *Transfer) uploadError(ctx echo.Context, err error) error {
	if errors.Is(err, services.ErrUploadNotFound) {
		return domain.NewNotFoundError("upload")
	}
	if errors.Is(err, services.ErrUploadTaken) {
		return h.render(ctx, newEmptyPlace(webcomponents.NewHeading("File already imported"), "This file was already submitted", "Upload the file again if the earlier import failed."), http.StatusOK)
	}
	return domain.NewValidationError("The file cannot be imported.", err.Error())
}

func (h *Transfer) export(kind, format string) echo.HandlerFunc {
	return func(ctx echo.Context) error {
		var output bytes.Buffer
		var err error
		owner := contextx.User(ctx).ID
		switch kind {
		case "links":
			var file domain.LinksFile
			file, err = h.exports.ExportLinks(ctx.Request().Context(), owner)
			if err == nil {
				err = services.WriteLinks(&output, format, file)
			}
		case "notes":
			var file domain.NotesFile
			file, err = h.exports.ExportNotes(ctx.Request().Context(), owner)
			if err == nil {
				err = services.WriteNotes(&output, format, file)
			}
		case "catalogs":
			var file domain.CatalogsFile
			file, err = h.exports.ExportCatalogs(ctx.Request().Context(), owner)
			if err == nil {
				err = services.WriteCatalogs(&output, file)
			}
		}
		if errors.Is(err, services.ErrNoMarkdownNotes) {
			return domain.NewValidationError("There are no live notes to export as Markdown.")
		}
		if err != nil {
			return domain.NewInternalError(err)
		}
		return transferDownload(ctx, kind, format, output.Bytes())
	}
}

// Workpod downloads the owned live workpod; foreign and deleted identities answer 404.
func (h *Transfer) Workpod(ctx echo.Context) error {
	id, err := uuid.Parse(ctx.Param("uuid"))
	if err != nil {
		return domain.NewNotFoundError("workpod")
	}
	file, err := h.exports.ExportWorkpod(ctx.Request().Context(), contextx.User(ctx).ID, id)
	if ent.IsNotFound(err) {
		return domain.NewNotFoundError("workpod")
	}
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	var output bytes.Buffer
	if err = services.WriteWorkpod(&output, file); err != nil {
		return domain.NewInternalError(err)
	}
	taken := map[string]bool{}
	safe := domain.NoteFileName(file.Name, taken)
	return transferDownload(ctx, "workpod-"+strings.TrimPrefix(safe[:len(safe)-3], "note-"), "json", output.Bytes())
}

func transferDownload(ctx echo.Context, kind, format string, data []byte) error {
	types := map[string]string{"csv": "text/csv; charset=utf-8", "html": "text/html; charset=utf-8", "json": "application/json", "zip": "application/zip"}
	filename := "linkwy-" + time.Now().Format("2006-01-02") + "." + format // the archive: everything, so no kind
	if kind != "" {
		filename = "linkwy-" + kind + "-" + time.Now().Format("2006-01-02") + "." + format
	}
	ctx.Response().Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	ctx.Response().Header().Set("Cache-Control", "private, no-store")
	ctx.Response().Header().Set("X-Content-Type-Options", "nosniff")
	return ctx.Blob(http.StatusOK, types[format], data)
}
