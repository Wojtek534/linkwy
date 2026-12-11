package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/form"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

type profileForm struct {
	Name string `form:"name" label:"Name" autocomplete:"name"`
}

// Account serves the signed-in user's profile in both editions.
type Account struct {
	shell        *shell
	users        adapter.UserRepository
	server       bool
	profiles     *services.Profiles
	uploads      *services.Uploads
	profileLimit int64
}

func init() { Register(new(Account)) }

// Init takes the profile store and the page shell from the container.
func (h *Account) Init(c *services.Container) error {
	h.server = c.Config.Edition == domain.EditionServer
	h.profiles, h.uploads = services.NewProfiles(c), c.Uploads
	h.profileLimit = c.Config.Upload.AppearanceBytes()
	h.users, h.shell = c.Repository.UserRepository, newShell(c)
	return nil
}

// Routes returns the profile page and its scoped write.
func (h *Account) Routes() []Route {
	routes := []Route{
		{Method: http.MethodGet, Path: "/settings/account/profile.zip", Name: routenames.SettingsProfileExport, Guard: GuardUser, Handler: h.ExportProfile},
		{Method: http.MethodPost, Path: "/settings/account/profile", Name: routenames.SettingsProfileImport, Guard: GuardUser, Upload: true, Handler: h.ImportProfile},
		{Method: http.MethodGet, Path: "/settings/account/profile", Name: routenames.SettingsProfilePreview, Guard: GuardUser, Handler: h.PreviewProfile},
		{Method: http.MethodPost, Path: "/settings/account/profile/apply", Name: routenames.SettingsProfileApply, Guard: GuardUser, Handler: h.ApplyProfile},
		{Method: http.MethodPost, Path: "/settings/account/profile/cancel", Name: routenames.SettingsProfileCancel, Guard: GuardUser, Handler: h.CancelProfile},
		{Method: http.MethodGet, Path: "/settings/account", Name: routenames.SettingsAccount, Guard: GuardUser, Handler: h.Show},
		{Method: http.MethodPost, Path: "/settings/account/name", Name: routenames.SettingsAccountName, Guard: GuardUser, Handler: h.SaveName},
	}
	if h.server {
		routes = append(routes, Route{Method: http.MethodGet, Path: "/settings/account/deletion", Name: routenames.AccountDeletion, Guard: GuardUser, Handler: h.Deletion})
	}
	return routes
}

// Show reads the persisted profile.
func (h *Account) Show(ctx echo.Context) error {
	name, err := h.users.ProfileName(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	return h.profile(ctx, profileForm{Name: name}, nil)
}

// SaveName validates the submitted name against the schema, including its UTF-8 byte limit.
func (h *Account) SaveName(ctx echo.Context) error {
	var values profileForm
	sub, err := form.Submit(ctx, &values)
	if err != nil {
		return domain.NewValidationError("The name could not be read.")
	}
	if user.NameValidator(values.Name) != nil {
		sub.SetError("name", "Use a name of at most 100 UTF-8 bytes.")
	}
	if !sub.Valid() {
		return h.profile(ctx, values, sub.Errors())
	}
	if err := h.users.SetProfileName(ctx.Request().Context(), contextx.User(ctx).ID, values.Name); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAccount)+"?saved=name")
}

func (h *Account) profile(ctx echo.Context, values profileForm, failed map[string]string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	edit, err := webcomponents.NewForm(address(ctx, routenames.SettingsAccountName), contextx.CSRFToken(ctx), "Save name").From(values, failed, nil)
	if err != nil {
		return domain.NewInternalError(err)
	}
	view := placeView{Heading: webcomponents.NewHeading("Account"), Tabs: settingsTabs(ctx, routenames.SettingsAccount)}
	if ctx.Request().Method == http.MethodGet && ctx.QueryParam("saved") == "name" {
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Name saved", "").WithVariant(webcomponents.MessageSuccess)})
	}
	profile := webcomponents.NewSection("profile", "Profile").Add(webcomponents.KindForm, edit).
		WithText("Export or import how Linkwy looks. Your library and account details stay as they are.").
		Add(webcomponents.KindLink, webcomponents.NewLink("Export profile", address(ctx, routenames.SettingsProfileExport)).AsButton()).
		Add(webcomponents.KindForm, h.profileUpload(ctx, ""))
	view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindSection, Component: profile})
	if ctx.Request().Method == http.MethodGet && ctx.QueryParam("saved") == "profile" {
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Profile applied", "Your appearance is saved. Your library is unchanged.").WithVariant(webcomponents.MessageSuccess)})
	}
	if logout := address(ctx, routenames.SignOut); logout != "" {
		security := webcomponents.NewSection("security", "Sign-in and security")
		owner := contextx.User(ctx)
		csrf := contextx.CSRFToken(ctx)
		security.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.AccountPassword), csrf, "Change password").Add(webcomponents.KindField, webcomponents.NewField("password", "New password").WithType("password").WithAutocomplete("new-password").WithHelp("Use at least 15 characters. Changing your password signs you out on every device.")))
		factor := func(action, label string) {
			security.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.AccountFactor, action), csrf, label))
		}
		if owner.SecondFactorConfirmedAt == nil {
			factor("enable", "Set up authenticator")
		} else {
			factor("replace", "Replace authenticator")
			if owner.UserRole != domain.UserRoleAdmin {
				factor("disable", "Disable authenticator")
			}
		}

		danger := webcomponents.NewSection("danger", "Danger zone")
		if due := owner.ScheduledDeletionAt; due != nil {
			danger.WithText("Deletion requested. You can cancel until " + due.UTC().Format("2 January 2006 at 15:04 UTC") + ".")
			if time.Now().Before(*due) {
				danger.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.AccountDeletionChange, "cancel"), csrf, "Cancel deletion"))
			}
		} else {
			if ctx.QueryParam("saved") == "cancelled" {
				danger.WithText("Deletion cancelled. Your account is active.")
			}
			danger.Add(webcomponents.KindLink, webcomponents.NewLink("Delete account…", address(ctx, routenames.AccountDeletion)).AsButton())
		}
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindSection, Component: security}, webcomponents.Part{Kind: webcomponents.KindSection, Component: danger})
	}
	return h.shell.renderStatus(ctx, lib, view, statusOf(failed))
}

// Deletion shows the account, cancellation period and affected data before the user commits.
func (h *Account) Deletion(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	section := webcomponents.NewSection("delete-account", contextx.User(ctx).Email).
		WithText("You have seven days to cancel in Account. After that, the daily job deactivates your account and revokes sessions and API keys. Thirty days after deactivation, Linkwy deletes your library, private files and server-managed backups.").
		Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.AccountDeletionChange, "request"), contextx.CSRFToken(ctx), "Request deletion").WithHidden("confirmed", "yes").AsDanger().WithCancel("Keep account", address(ctx, routenames.SettingsAccount)))
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading("Delete account?"), Body: []webcomponents.Part{{Kind: webcomponents.KindSection, Component: section}}})
}

// ExportProfile downloads the validated look-only archive as an attachment.
func (h *Account) ExportProfile(ctx echo.Context) error {
	var output bytes.Buffer
	if err := h.profiles.WriteProfile(ctx.Request().Context(), contextx.User(ctx), &output); err != nil {
		if errors.Is(err, domain.ErrProfile) || errors.Is(err, services.ErrAppearanceTooLarge) {
			return domain.NewValidationError("Your profile could not be exported.", err.Error())
		}
		return domain.NewInternalError(err)
	}
	ctx.Response().Header().Set("Content-Disposition", "attachment; filename=linkwy-profile-"+time.Now().Format("2006-01-02")+".zip")
	ctx.Response().Header().Set("Cache-Control", "private, no-store")
	ctx.Response().Header().Set("X-Content-Type-Options", "nosniff")
	return ctx.Blob(http.StatusOK, "application/zip", output.Bytes())
}

func (h *Account) profileUpload(ctx echo.Context, message string) *webcomponents.Form {
	field := webcomponents.NewField("file", "Profile file").WithHelp(fmt.Sprintf("A Linkwy profile .zip, at most %d MB. Preview every change before applying it.", h.profileLimit>>20))
	field.Error = message
	return webcomponents.NewForm(address(ctx, routenames.SettingsProfileImport), contextx.CSRFToken(ctx), "Import profile").Add(webcomponents.KindFileUpload, webcomponents.NewFileUpload(field, ".zip"))
}

func (h *Account) profileError(ctx echo.Context, message string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	return h.shell.renderStatus(ctx, lib, placeView{Heading: webcomponents.NewHeading("Import profile"), Tabs: settingsTabs(ctx, routenames.SettingsAccount), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: h.profileUpload(ctx, message)}, {Kind: webcomponents.KindLink, Component: webcomponents.NewLink("Back to account", address(ctx, routenames.SettingsAccount))}}}, http.StatusUnprocessableEntity)
}

// ImportProfile keeps and validates the whole upload, then redirects to its reloadable preview.
func (h *Account) ImportProfile(ctx echo.Context) error {
	owner := contextx.User(ctx)
	upload, err := h.uploads.KeepFile(ctx.Request(), owner.UUID, "file", h.profileLimit)
	if err != nil {
		return h.profileError(ctx, "Choose a profile .zip within the upload limit.")
	}
	file, err := h.uploads.Open(owner.UUID, upload.Token)
	if err != nil {
		return domain.NewInternalError(err)
	}
	_, readErr := h.profiles.ReadProfile(file, file.Size)
	closeErr := file.Close()
	if readErr != nil || upload.Ending != "zip" {
		if err := h.uploads.Remove(owner.UUID, upload.Token); err != nil {
			return domain.NewInternalError(err)
		}
		if readErr == nil {
			readErr = domain.ErrProfile
		}
		return h.profileError(ctx, readErr.Error())
	}
	if closeErr != nil {
		return domain.NewInternalError(closeErr)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsProfilePreview)+"?token="+upload.Token)
}

func (h *Account) waitingProfile(ctx echo.Context, token string) (*domain.Profile, error) {
	file, err := h.uploads.Open(contextx.User(ctx).UUID, token)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return h.profiles.ReadProfile(file, file.Size)
}

// PreviewProfile lists every choice from and to, each install, collision and missing choice.
func (h *Account) PreviewProfile(ctx echo.Context) error {
	token := ctx.QueryParam("token")
	p, err := h.waitingProfile(ctx, token)
	if err != nil {
		return h.profileError(ctx, "This profile is no longer waiting. Import it again.")
	}
	return h.renderProfilePreview(ctx, p, token, "", http.StatusOK)
}

func profileChoices(look domain.ArchiveAppearance) []string {
	value := func(word, start string) string {
		if word == "" {
			return start
		}
		return word
	}
	size := "Theme default"
	if look.FontSize != 0 {
		size = strconv.Itoa(look.FontSize) + " px"
	}
	return []string{string(look.Mode), look.Theme, value(look.AccentColor, "Theme default"), value(look.FontInterface, "Theme default"), value(look.FontText, "Theme default"), value(look.FontMonospace, "Theme default"), size, value(strings.Join(look.Snippets, ", "), "None"), look.IconPack, value(string(look.NoteWidth), "normal"), value(string(look.NoteSpacing), "normal"), value(string(look.NoteHeadings), "normal"), value(string(look.NoteCode), "framed")}
}

func (h *Account) renderProfilePreview(ctx echo.Context, p *domain.Profile, token, message string, status int) error {
	preview, err := h.profiles.PreviewProfile(ctx.Request().Context(), contextx.User(ctx), p)
	if err != nil {
		return h.profileFailure(ctx, err)
	}
	table := webcomponents.NewTable("Profile choices").AddColumn("Setting").AddColumn("From").AddColumn("To")
	before, after := profileChoices(preview.Before), profileChoices(preview.After)
	for i, label := range []string{"Mode", "Theme", "Accent", "Interface font", "Text font", "Monospace font", "Font size", "Enabled snippets, in order", "Icon pack", "Note column width", "Note line spacing", "Note headings", "Note code blocks"} {
		table.AddRow(webcomponents.TextCell(label), webcomponents.TextCell(before[i]), webcomponents.TextCell(after[i]))
	}
	section := webcomponents.NewSection("profile-preview", "What will change").WithText("Only your appearance changes. Your library and account details stay as they are.").Add(webcomponents.KindTable, table)
	if message != "" {
		section.Add(webcomponents.KindMessage, webcomponents.NewMessage("Profile not applied", message).WithVariant(webcomponents.MessageWarning))
	}
	files := webcomponents.NewKeyValue()
	for _, file := range preview.Files {
		files.Add("File", file)
	}
	for _, notice := range preview.Notices {
		files.Add("Fallback", notice)
	}
	if len(files.Rows) > 0 {
		section.Add(webcomponents.KindKeyValue, files)
	}
	section.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.SettingsProfileApply), contextx.CSRFToken(ctx), "Apply profile").WithHidden("token", token).WithHidden("stamp", preview.Stamp))
	section.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.SettingsProfileCancel), contextx.CSRFToken(ctx), "Cancel").WithHidden("token", token))
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	return h.shell.renderStatus(ctx, lib, placeView{Heading: webcomponents.NewHeading("Preview profile"), Tabs: settingsTabs(ctx, routenames.SettingsAccount), Body: []webcomponents.Part{{Kind: webcomponents.KindSection, Component: section}}}, status)
}

// ApplyProfile consumes an account-owned upload once, after checking the preview has not changed.
func (h *Account) ApplyProfile(ctx echo.Context) error {
	token := ctx.FormValue("token")
	p, err := h.waitingProfile(ctx, token)
	if err != nil {
		return h.profileError(ctx, "This profile is no longer waiting. Import it again.")
	}
	preview, err := h.profiles.PreviewProfile(ctx.Request().Context(), contextx.User(ctx), p)
	if err != nil {
		return h.profileFailure(ctx, err)
	}
	if ctx.FormValue("stamp") != preview.Stamp {
		return h.renderProfilePreview(ctx, p, token, "Your appearance or files changed. Check the updated choices before applying.", http.StatusConflict)
	}
	file, err := h.uploads.Take(contextx.User(ctx).UUID, token)
	if errors.Is(err, services.ErrUploadTaken) || errors.Is(err, services.ErrUploadNotFound) {
		return h.profileError(ctx, "This profile was already applied or cancelled. Import it again.")
	}
	if err != nil {
		return domain.NewInternalError(err)
	}
	defer file.Close()
	p, err = h.profiles.ReadProfile(file, file.Size)
	if err == nil {
		err = h.profiles.ApplyProfile(ctx.Request().Context(), contextx.User(ctx), p, preview.Stamp)
	}
	if err != nil {
		return h.profileFailure(ctx, err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAccount)+"?saved=profile")
}

// CancelProfile discards only this account's waiting upload and changes no appearance choice.
func (h *Account) CancelProfile(ctx echo.Context) error {
	if err := h.uploads.Remove(contextx.User(ctx).UUID, ctx.FormValue("token")); err != nil {
		return domain.NewInternalError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAccount))
}

// profileFailure keeps input refusals beside the upload while system failures use the shared error page.
func (h *Account) profileFailure(ctx echo.Context, err error) error {
	for _, kind := range []error{domain.ErrProfile, services.ErrCSS, services.ErrSVG, services.ErrAppearanceTooLarge, services.ErrAppearanceName, services.ErrAppearanceContent, services.ErrAppearanceFull, services.ErrManifest, services.ErrThemeInstall, services.ErrThemeExists, services.ErrIconPack, services.ErrSnippetExists} {
		if errors.Is(err, kind) {
			return h.profileError(ctx, "Profile not applied. Import it again: "+err.Error())
		}
	}
	return domain.NewInternalError(err)
}
