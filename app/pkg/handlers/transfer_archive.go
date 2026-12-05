package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const (
	// copyAside names the copy of the database the desktop makes before a library is replaced: the
	// database's name, this, and the moment.
	copyAside     = "linkwy.db.bak-"
	copyAsideTime = "2006-01-02-150405"
)

// Archive downloads the account's whole library as one Linkwy archive, written whole before its first
// byte is sent, so that a library that cannot be written is answered as an error and not as half a file.
func (h *Transfer) Archive(ctx echo.Context) error {
	var output bytes.Buffer
	if err := h.archives.Export(ctx.Request().Context(), contextx.User(ctx), &output); err != nil {
		if errors.Is(err, domain.ErrArchive) {
			return domain.NewValidationError("Your library cannot be exported as it stands.", err.Error())
		}
		return domain.NewInternalError(err)
	}
	return transferDownload(ctx, "", "zip", output.Bytes())
}

// waitingArchive opens the request's waiting upload and, where it is a Linkwy archive, reads and checks it
// whole. It reports false for a file of another kind, which the import of one kind reads.
func (h *Transfer) waitingArchive(ctx echo.Context) (*domain.Archive, bool, error) {
	file, err := h.uploads.Open(contextx.User(ctx).UUID, ctx.Param("token"))
	if err != nil {
		return nil, false, err
	}
	defer file.Close()
	if !services.IsArchive(file, file.Size) {
		return nil, false, nil
	}
	archive, err := h.archives.Read(file, file.Size)
	return archive, true, err
}

// takenArchive takes the request's upload, once, and reads it as an archive.
func (h *Transfer) takenArchive(ctx echo.Context) (*domain.Archive, error) {
	file, err := h.uploads.Take(contextx.User(ctx).UUID, ctx.Param("token"))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return h.archives.Read(file, file.Size)
}

// archiveCounts lists what an archive holds, or what an import wrote.
func archiveCounts(counts domain.ArchiveCounts) *webcomponents.KeyValue {
	values := webcomponents.NewKeyValue()
	for _, row := range []struct {
		name  string
		count int
	}{
		{"Links", counts.Links}, {"Notes", counts.Notes}, {"Catalogs", counts.Catalogs}, {"Tags", counts.Tags}, {"Rules", counts.Rules},
		{"Workpods", counts.Workpods}, {"Workspaces", counts.Workspaces}, {"Pins", counts.Pins}, {"Sites' icons", counts.SiteIcons},
		{"Themes", counts.Themes}, {"Snippets", counts.Snippets}, {"Icon packs", counts.IconPacks},
	} {
		values.Add(row.name, strconv.Itoa(row.count))
	}
	return values
}

// archivePreview shows what an archive holds and what importing it will do. Into an empty library it
// offers the import; where the library holds anything it says the import is refused, and offers to put
// the archive in the library's place.
func (h *Transfer) archivePreview(ctx echo.Context, archive *domain.Archive, status int) error {
	owner, token := contextx.User(ctx), ctx.Param("token")
	empty, err := h.archives.Empty(ctx.Request().Context(), owner.ID)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	manifest := archive.Manifest
	summary := webcomponents.NewSection("import-archive", "What it will do").
		WithText("A Linkwy archive holds a whole library: every link, note, catalog, tag, rule, workpod, workspace and pin, the Trash, and how Linkwy looks.")
	if empty {
		summary.Add(webcomponents.KindMessage, webcomponents.NewMessage("Your library is empty", "The archive is imported whole, or not at all.").WithVariant(webcomponents.MessageInfo))
		summary.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.ImportConfirm, token), contextx.CSRFToken(ctx), "Import the archive"))
	} else {
		summary.Add(webcomponents.KindMessage, webcomponents.NewMessage("Your library is not empty",
			"An archive is imported into an empty library only, so nothing is mixed or doubled. It can stand in place of your library instead: everything your library holds now is then removed.").
			WithVariant(webcomponents.MessageWarning))
		summary.Add(webcomponents.KindLink, webcomponents.NewLink("Replace this library…", address(ctx, routenames.ImportReplace, token)).AsButton())
	}
	summary.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.ImportCancel, token), contextx.CSRFToken(ctx), "Cancel"))
	holds := webcomponents.NewSection("import-archive-holds", "What the archive holds").
		Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().
			Add("Written", manifest.WrittenAt.Local().Format("2 January 2006, 15:04")).
			Add("By", "Linkwy "+manifest.AppVersion+", "+string(manifest.Edition)).
			Add("Format", strconv.Itoa(manifest.Format))).
		Add(webcomponents.KindKeyValue, archiveCounts(manifest.Counts))
	columns := webcomponents.NewColumns("import-preview").AsWideEnd().AddStart(webcomponents.KindSection, summary).AddEnd(webcomponents.KindSection, holds)
	return h.render(ctx, placeView{Heading: webcomponents.NewHeading("Preview import"), Body: []webcomponents.Part{{Kind: webcomponents.KindColumns, Component: columns}}}, status)
}

// archiveImport imports the waiting archive: into the empty library, or in place of the library. The
// library is looked at before the upload is taken, so that an import that would be refused leaves the
// file waiting for the other choice; the import's own transaction is what holds the rule.
func (h *Transfer) archiveImport(ctx echo.Context, archive *domain.Archive, replace bool) error {
	owner := contextx.User(ctx)
	if !replace {
		empty, err := h.archives.Empty(ctx.Request().Context(), owner.ID)
		if err != nil {
			return domain.NewDatabaseError(err)
		}
		if !empty {
			return h.archivePreview(ctx, archive, http.StatusUnprocessableEntity)
		}
	}
	var aside string
	if replace && h.edition == domain.EditionDesktop {
		aside = filepath.Join(h.dataDir, copyAside+time.Now().Format(copyAsideTime))
		if err := h.database.Copy(ctx.Request().Context(), aside); err != nil {
			return domain.NewInternalError(err)
		}
	}
	taken, err := h.takenArchive(ctx)
	if err != nil {
		return h.uploadError(ctx, err)
	}
	result, err := h.archives.Import(ctx.Request().Context(), owner, taken, replace)
	if errors.Is(err, domain.ErrLibraryNotEmpty) {
		return domain.NewValidationError("Your library is not empty, so the archive was not imported. Upload it again to replace your library with it.")
	}
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	logx.Ctx(ctx).Info("an archive was imported", "replaced", replace, "links", result.Written.Counts.Links, "notes", result.Written.Counts.Notes, "user", owner.UUID.String())
	return h.archiveResult(ctx, result, replace, aside)
}

// archiveResult says what an archive's import wrote and what it left out.
func (h *Transfer) archiveResult(ctx echo.Context, result services.ArchiveResult, replaced bool, aside string) error {
	counts := result.Written.Counts
	counts.Themes, counts.Snippets, counts.IconPacks = result.Themes, result.Snippets, result.IconPacks
	title := "Archive imported"
	if replaced {
		title = "Library replaced"
	}
	body := []webcomponents.Part{{Kind: webcomponents.KindKeyValue, Component: archiveCounts(counts)}}
	notes := webcomponents.NewKeyValue()
	if aside != "" {
		notes.AddMono("Your earlier library", aside)
	}
	if fetched := len(result.Written.Fetch); fetched > 0 {
		notes.Add("Being fetched", fmt.Sprintf("%d links the archive has no title of.", fetched))
	}
	if result.Reported > 0 {
		notes.Add("Left out", fmt.Sprintf("%d links your Safe Browsing check reports as harmful.", result.Reported))
	}
	if result.Unchecked {
		notes.Add("Security check", "Addresses were not checked because the service could not be reached.")
	}
	if result.AlreadyThere > 0 {
		notes.Add("Kept as they are", fmt.Sprintf("%d themes, snippets or icon packs you already have under their names.", result.AlreadyThere))
	}
	for _, refused := range result.LeftOut {
		notes.Add("Not installed", refused)
	}
	if len(notes.Rows) > 0 {
		body = append(body, webcomponents.Part{Kind: webcomponents.KindKeyValue, Component: notes})
	}
	body = append(body, webcomponents.Part{Kind: webcomponents.KindLink, Component: webcomponents.NewLink("Open your library", address(ctx, routenames.Library))})
	return h.render(ctx, placeView{Heading: webcomponents.NewHeading(title), Body: body}, http.StatusOK)
}

// ReplaceAsk asks, on a page of its own, whether the waiting archive is to stand in place of the library:
// it names what the archive holds, and what is removed.
func (h *Transfer) ReplaceAsk(ctx echo.Context) error {
	archive, isArchive, err := h.waitingArchive(ctx)
	if err != nil {
		return h.uploadError(ctx, err)
	}
	if !isArchive {
		return domain.NewNotFoundError("archive")
	}
	token, manifest := ctx.Param("token"), archive.Manifest
	text := "Everything your library holds now — every link, note, catalog, tag, rule, workpod, workspace and pin, and the Trash — is removed, and the archive's library stands in its place. This cannot be undone here."
	if h.edition == domain.EditionDesktop {
		text = "Everything your library holds now — every link, note, catalog, tag, rule, workpod, workspace and pin, and the Trash — is removed, and the archive's library stands in its place. Linkwy first copies your library as it is into its data folder."
	}
	form := webcomponents.NewForm(address(ctx, routenames.ImportReplaceConfirm, token), contextx.CSRFToken(ctx), "Replace my library").
		WithHidden(fieldConfirmed, confirmedYes).AsDanger().WithCancel("Cancel", address(ctx, routenames.ImportPreview, token))
	section := webcomponents.NewSection("import-replace", "Replace your library with this archive?").WithText(text).
		Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().
			Add("The archive was written", manifest.WrittenAt.Local().Format("2 January 2006, 15:04")).
			Add("It holds", fmt.Sprintf("%d links, %d notes, %d catalogs, %d tags, %d workpods and %d workspaces", manifest.Counts.Links, manifest.Counts.Notes,
				manifest.Counts.Catalogs, manifest.Counts.Tags, manifest.Counts.Workpods, manifest.Counts.Workspaces))).
		Add(webcomponents.KindForm, form)
	return h.render(ctx, placeView{Heading: webcomponents.NewHeading("Replace this library"), Body: []webcomponents.Part{{Kind: webcomponents.KindSection, Component: section}}}, http.StatusOK)
}

// Replace puts the waiting archive in the library's place, once it was asked for on the page that asks.
func (h *Transfer) Replace(ctx echo.Context) error {
	if ctx.FormValue(fieldConfirmed) != confirmedYes {
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.ImportReplace, ctx.Param("token")))
	}
	archive, isArchive, err := h.waitingArchive(ctx)
	if err != nil {
		return h.uploadError(ctx, err)
	}
	if !isArchive {
		return domain.NewNotFoundError("archive")
	}
	return h.archiveImport(ctx, archive, true)
}
