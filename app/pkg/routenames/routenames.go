// Package routenames names every route of the program, so that a template or a redirect asks for a route by its
// name and never writes its path.
package routenames

// The routes that are no page of the app.
const (
	// Search answers the library palette.
	Search = "search"
	// Home is the program's own address, which leads to the library.
	Home = "home"
	// SignIn opens the server credential form.
	SignIn = "auth.sign-in"
	// SignOut ends the current server session.
	SignOut = "auth.sign-out"
	// AccountPassword changes the current server user’s password.
	AccountPassword = "account.password"
	// AccountDeletion shows the server account deletion terms.
	AccountDeletion = "account.deletion"
	// AccountDeletionChange schedules or cancels an account deletion.
	AccountDeletionChange = "account.deletion.change"
	// AccountFactor manages the current user's authenticator.
	AccountFactor = "account.factor"
	// Setup shows the first-admin form.
	Setup = "setup"
	// SetupCreate creates the first admin on an unused server.
	SetupCreate = "setup.create"
	// Up answers whether the program runs, to whatever watches it.
	Up = "up"
	// Robots tells a crawler that a server's pages are nobody's to index.
	Robots = "robots"
	// Static is a file built into the program: the stylesheet, a script, the font.
	Static = "static"
)

// The places of the library.
const (
	// Dashboard is the page of what is pinned, and of what was used and added last.
	Dashboard = "dashboard"
	// Library is All items, and with a filter in its address the links, the notes or what has no tag.
	Library = "library"
	// LibraryUsed and LibraryAdded show the latest opened links and saved items.
	LibraryUsed  = "library.used"
	LibraryAdded = "library.added"
	// LibraryUnsorted is what stands in no catalog.
	LibraryUnsorted = "library.unsorted"
	// LibraryTrash is what was deleted and still waits.
	LibraryTrash = "library.trash"
	// LibraryCatalogs lists the active catalogs of the current user.
	LibraryCatalogs = "library.catalogs"
	// LibraryCatalog is one catalog: its items, or its rules.
	LibraryCatalog = "library.catalog"
	// LibraryTag is one tag: its items, or its rules.
	LibraryTag = "library.tag"
	// Link is one link's own page.
	Link = "link"
	// Note is one note's own page.
	Note = "note"
	// LibraryBulk takes an action on the rows ticked in a list: fetch again, or delete.
	LibraryBulk = "library.bulk"
	// Icon is a site's icon, as a link's row shows it.
	Icon = "icon"
	// AppearanceThemeFile is a file of a theme: its stylesheet, a font, an image.
	AppearanceThemeFile = "appearance.theme.file"
	// AppearanceSnippet is a CSS snippet of the user's own.
	AppearanceSnippet = "appearance.snippet"
	// AppearanceQuick is the stylesheet of the account's quick settings.
	AppearanceQuick = "appearance.quick"
	// AppearanceSwatches is the stylesheet that gives each installed theme's swatch its colours.
	AppearanceSwatches = "appearance.swatches"
	// AppearanceStamp says whether the account's stylesheets changed, and names them.
	AppearanceStamp = "appearance.stamp"
)

// What is done with a link, beside its page.
const (
	// LinkCreate saves a link from its address.
	LinkCreate = "link.create"
	// LinkPane is a link in the detail pane, as a part of a page.
	LinkPane = "link.pane"
	// LinkEdit is where a link's words are edited, and LinkUpdate saves them.
	LinkEdit   = "link.edit"
	LinkUpdate = "link.update"
	// LinkRefetch fetches a link's page again.
	LinkRefetch = "link.refetch"
	// LinkUsed records that a link was opened.
	LinkUsed = "link.used"
	// LinkDelete asks whether a link is to be deleted, and deletes it once that is confirmed.
	LinkDelete = "link.delete"
)

// The pages the Add menu leads to, one for each thing it makes.
const (
	// LinkNew is where a link is saved.
	LinkNew = "link.new"
	// NoteNew is where a note is written.
	NoteNew = "note.new"
	// CatalogNew is where a catalog is made.
	CatalogNew = "catalog.new"
	// WorkpodNew is where a workpod is made.
	WorkpodNew = "workpod.new"
	// WorkspaceNew is where a workspace is made.
	WorkspaceNew = "workspace.new"
)

// The places of the workspaces.
const (
	// Workspace is one workspace's board.
	Workspace = "workspace"
	// Workpods is All workpods.
	Workpods = "workpods"
	// Workpod is one workpod's page.
	Workpod = "workpod"
)

// The pages of Settings.
const (
	// Settings leads to the first page of Settings.
	Settings = "settings"
	// SettingsProfileExport downloads a look-only profile.
	SettingsProfileExport = "settings.account.profile.export"
	// SettingsProfileImport validates a look-only upload.
	SettingsProfileImport = "settings.account.profile.import"
	// SettingsProfilePreview shows a waiting profile's changes.
	SettingsProfilePreview = "settings.account.profile.preview"
	// SettingsProfileApply applies a confirmed look-only profile.
	SettingsProfileApply = "settings.account.profile.apply"
	// SettingsProfileCancel discards a waiting profile.
	SettingsProfileCancel = "settings.account.profile.cancel"
	// SettingsAccount is the user's own account.
	SettingsAccount = "settings.account"
	// SettingsAccountName updates the signed-in user's name.
	SettingsAccountName = "settings.account.name"
	// SettingsAppearance is the mode, the theme, the snippets and the icon pack.
	SettingsAppearance = "settings.appearance"
	// SettingsTags is every tag.
	SettingsTags = "settings.tags"
	// SettingsRules is every rule.
	SettingsRules = "settings.rules"
	// SettingsImportExport is the import, the export and the backups.
	SettingsImportExport = "settings.import-export"
	// SettingsServices is what Linkwy asks of other services and of the computer.
	SettingsServices = "settings.services"
	// SettingsAPIKeys is the keys of the user's scripts and extensions.
	SettingsAPIKeys = "settings.api-keys"
	// SettingsServicesSave saves what the Services page sets.
	SettingsServicesSave = "settings.services.save"
	// SettingsAppearanceMode keeps the mode the account shows in.
	SettingsAppearanceMode = "settings.appearance.mode"
)

// The pages of the admin area.
const (
	// Admin leads to the first page of the admin area.
	Admin = "admin"
	// AdminUsers is a server's accounts.
	AdminUsers = "admin.users"
	// AdminUserNew shows the account creation form.
	AdminUserNew = "admin.users.new"
	// AdminUserCreate creates a server account.
	AdminUserCreate = "admin.users.create"
	// AdminUser shows one named account.
	AdminUser = "admin.users.account"
	// AdminUserForm confirms a change to the named account.
	AdminUserForm = "admin.users.form"
	// AdminUserChange applies the confirmed account action.
	AdminUserChange = "admin.users.change"
	// AdminTrustedDomains is the changes to the built-in list of trusted sites.
	AdminTrustedDomains = "admin.trusted-domains"
	// AdminDomainForm shows the form for one change to domain trust.
	AdminDomainForm = "admin.trusted-domains.form"
	// AdminDomainChange applies a change to domain trust.
	AdminDomainChange = "admin.trusted-domains.change"
	// AdminTaskView shows one queue state.
	AdminTaskView = "admin.tasks.view"
	// AdminTaskDetail shows the metadata of a queued task.
	AdminTaskDetail = "admin.tasks.detail"
	// AdminCompletedTask shows the outcome of a completed task.
	AdminCompletedTask = "admin.tasks.completed"
	// AdminMetrics exposes the optional queue counters.
	AdminMetrics = "admin.metrics"
	// AdminTasks is the background jobs.
	AdminTasks = "admin.tasks"
)

// The development pages, which a release does not have.
const (
	// DevComponents is the page that shows every component in every state, in both modes.
	DevComponents = "dev.components"
	// DevComponentsSubmit takes the sample form of that page.
	DevComponentsSubmit = "dev.components.submit"
	// DevComponentsSuggest answers the sample autocomplete of that page.
	DevComponentsSuggest = "dev.components.suggest"
	// DevComponentsPane answers with a sample item's detail pane, as the library's rows ask for it.
	DevComponentsPane = "dev.components.pane"
	// DevComponentsSearch answers the sample search palette with what it found.
	DevComponentsSearch = "dev.components.search"
	// DevComponentsToast answers with a sample toast, as an action of that page.
	DevComponentsToast = "dev.components.toast"
	// DevScripts is the page on which every vendored script is set to work.
	DevScripts = "dev.scripts"
	// DevScriptsFragment is the part of that page htmx fetches.
	DevScriptsFragment = "dev.scripts.fragment"
)

// Actions on catalogs and document filing.
const (
	// CatalogCreate saves a catalog.
	CatalogCreate = "catalog.create"
	// CatalogEdit opens the catalog form.
	CatalogEdit = "catalog.edit"
	// CatalogUpdate saves its name and colour.
	CatalogUpdate = "catalog.update"
	// CatalogMove moves its whole subtree.
	CatalogMove = "catalog.move"
	// CatalogOrder saves sibling order.
	CatalogOrder = "catalog.order"
	// CatalogDelete confirms and deletes a subtree.
	CatalogDelete = "catalog.delete"
	// CatalogTags opens its tag picker.
	CatalogTags = "catalog.tags"
	// CatalogTagsSave saves its tag picker.
	CatalogTagsSave = "catalog.tags.save"
	// DocumentCatalogs opens an item's catalog picker.
	DocumentCatalogs = "document.catalogs"
	// DocumentCatalogsSave saves an item's catalog picker.
	DocumentCatalogsSave = "document.catalogs.save"
)

// Actions on tags and document tagging.
const (
	// TagNew is the new tag form.
	TagNew = "tag.new"
	// TagCreate saves a new tag.
	TagCreate = "tag.create"
	// TagEdit is the tag edit form.
	TagEdit = "tag.edit"
	// TagUpdate saves a tag's words and colour.
	TagUpdate = "tag.update"
	// TagOrder saves the order of tags.
	TagOrder = "tag.order"
	// TagDelete confirms and deletes a tag permanently.
	TagDelete = "tag.delete"
	// DocumentTags opens the tag picker.
	DocumentTags = "document.tags"
	// DocumentTagsSave saves the tag picker.
	DocumentTagsSave = "document.tags.save"
)

// Actions on rules.
const (
	// RuleCreate adds a pattern to a target.
	RuleCreate = "rule.create"
	// RuleEdit opens the existing rule's pattern form.
	RuleEdit = "rule.edit"
	// RuleUpdate saves a changed pattern.
	RuleUpdate = "rule.update"
	// RuleToggle pauses or resumes a rule.
	RuleToggle = "rule.toggle"
	// RuleDelete confirms and deletes a rule.
	RuleDelete = "rule.delete"
	// RuleApply queues rules for the current user's items.
	RuleApply = "rule.apply"
	// RulesFromSites adds missing site rules for an owned catalog.
	RulesFromSites = "rules.from-sites"
)

// Actions on notes.
const (
	// NoteCreate saves a new note.
	NoteCreate = "note.create"
	// NoteSave conditionally saves a note at its starting version.
	NoteSave = "note.save"
	// NotePane opens a note in the detail pane.
	NotePane = "note.pane"
	// NotePreview renders unsaved Markdown without storing it.
	NotePreview = "note.preview"
	// NoteDelete confirms and deletes a note.
	NoteDelete = "note.delete"
)

// Theme and quick-setting actions in Appearance.
const (
	// SettingsAppearanceTheme chooses the account's theme.
	SettingsAppearanceTheme = "settings.appearance.theme"
	// SettingsAppearanceNote saves the four note display choices.
	SettingsAppearanceNote = "settings.appearance.note"
	// SettingsAppearanceNoteReset clears the four note display choices.
	SettingsAppearanceNoteReset = "settings.appearance.note.reset"

	// SettingsAppearanceQuick saves the five quick settings.
	SettingsAppearanceQuick = "settings.appearance.quick"
	// SettingsAppearanceQuickReset clears all quick settings.
	SettingsAppearanceQuickReset = "settings.appearance.quick.reset"
	// SettingsAppearanceThemes lists installed themes.
	SettingsAppearanceThemes = "settings.appearance.themes"
	// SettingsAppearanceThemeInstall installs an uploaded theme.
	SettingsAppearanceThemeInstall = "settings.appearance.themes.install"
	// SettingsAppearanceThemeCreate creates a theme from the reference values.
	SettingsAppearanceThemeCreate = "settings.appearance.themes.create"
	// SettingsAppearanceThemeRemove confirms and removes an owned theme.
	SettingsAppearanceThemeRemove = "settings.appearance.themes.remove"
	// SettingsAppearanceThemeEdit opens a theme's CSS.
	SettingsAppearanceThemeEdit = "settings.appearance.themes.edit"
	// SettingsAppearanceThemeSave saves a versioned stylesheet.
	SettingsAppearanceThemeSave = "settings.appearance.themes.save"
	// AdminAppearanceThemes lists shared themes.
	AdminAppearanceThemes = "admin.appearance.themes"
	// AdminAppearanceThemeInstall installs a theme for everyone.
	AdminAppearanceThemeInstall = "admin.appearance.themes.install"
	// AdminAppearanceThemeRemove confirms and removes a shared theme.
	AdminAppearanceThemeRemove = "admin.appearance.themes.remove"
)

// CSS snippet actions in Appearance.
const (
	// SettingsAppearanceSnippetCreate starts a disabled snippet.
	SettingsAppearanceSnippetCreate = "settings.appearance.snippets.create"
	// SettingsAppearanceSnippetToggle saves an absolute switch state.
	SettingsAppearanceSnippetToggle = "settings.appearance.snippets.toggle"
	// SettingsAppearanceSnippetOrder saves cascade order.
	SettingsAppearanceSnippetOrder = "settings.appearance.snippets.order"
	// SettingsAppearanceSnippetEdit opens an owned snippet in the CSS editor.
	SettingsAppearanceSnippetEdit = "settings.appearance.snippets.edit"
	// SettingsAppearanceSnippetSave saves a versioned snippet.
	SettingsAppearanceSnippetSave = "settings.appearance.snippets.save"
	// SettingsAppearanceSnippetRemove confirms and removes a snippet.
	SettingsAppearanceSnippetRemove = "settings.appearance.snippets.remove"
	// SettingsAppearanceReload rereads the account's appearance files.
	SettingsAppearanceReload = "settings.appearance.reload"
)

// The icon picker and account and shared pack actions.
const (
	IconChoice                    = "icon-choice"
	SettingsAppearanceIconPack    = "settings.appearance.icons.pack"
	SettingsAppearanceIconInstall = "settings.appearance.icons.install"
	SettingsAppearanceIconRemove  = "settings.appearance.icons.remove"
	AdminAppearanceIcons          = "admin.appearance.icons"
	AdminAppearanceIconPack       = "admin.appearance.icons.pack"
	AdminAppearanceIconInstall    = "admin.appearance.icons.install"
	AdminAppearanceIconRemove     = "admin.appearance.icons.remove"
)

const (
	// WorkpodCreate names the workpod feature route.
	WorkpodCreate = "workpod-create"
	// WorkpodEdit names the workpod feature route.
	WorkpodEdit = "workpod-edit"
	// WorkpodUpdate names the workpod feature route.
	WorkpodUpdate = "workpod-update"
	// WorkpodHeaderNew names the workpod feature route.
	WorkpodHeaderNew = "workpod-header-new"
	// WorkpodHeaderCreate names the workpod feature route.
	WorkpodHeaderCreate = "workpod-header-create"
	// WorkpodHeaderEdit names the workpod feature route.
	WorkpodHeaderEdit = "workpod-header-edit"
	// WorkpodHeaderUpdate names the workpod feature route.
	WorkpodHeaderUpdate = "workpod-header-update"
	// WorkpodOrder names the workpod feature route.
	WorkpodOrder = "workpod-order"
	// WorkpodLineRemove names the workpod feature route.
	WorkpodLineRemove = "workpod-line-remove"
	// WorkpodDelete names the workpod feature route.
	WorkpodDelete = "workpod-delete"
	// DocumentWorkpods names the workpod feature route.
	DocumentWorkpods = "document-workpods"
	// DocumentWorkpodsSave names the workpod feature route.
	DocumentWorkpodsSave = "document-workpods-save"
	// WorkpodTags names the workpod feature route.
	WorkpodTags = "workpod-tags"
	// WorkpodTagsSave names the workpod feature route.
	WorkpodTagsSave = "workpod-tags-save"
)

const (
	// WorkspaceCreate names the workspace route.
	WorkspaceCreate = "workspace-create"
	// WorkspaceEdit names the workspace route.
	WorkspaceEdit = "workspace-edit"
	// WorkspaceUpdate names the workspace route.
	WorkspaceUpdate = "workspace-update"
	// WorkspaceOrder names the workspace route.
	WorkspaceOrder = "workspace-order"
	// WorkspaceCardAdd names the workspace route.
	WorkspaceCardAdd = "workspace-card-add"
	// WorkspaceCardUpdate names the workspace route.
	WorkspaceCardUpdate = "workspace-card-update"
	// WorkspaceCardRemove names the workspace route.
	WorkspaceCardRemove = "workspace-card-remove"
	// WorkspaceCardsOrder names the workspace route.
	WorkspaceCardsOrder = "workspace-cards-order"
	// WorkspaceDelete names the workspace route.
	WorkspaceDelete = "workspace-delete"
)

const (
	// Pin names the pin action.
	Pin = "pin"
	// PinOrder saves the order of pinned sidebar entries.
	PinOrder = "pin.order"
	// PinRemove names the unpin action.
	PinRemove = "pin.remove"
	// DashboardCustomize names the group preference action.
	DashboardCustomize = "dashboard.customize"
)

const (
	// TrashRestore names owned restore.
	TrashRestore = "trash.restore"
	// TrashDelete names permanent deletion.
	TrashDelete = "trash.delete"
	// TrashEmpty names owned emptying.
	TrashEmpty = "trash.empty"
)

const (
	// Start names the first-run creator.
	Start = "start"
	// StartSave names its form submission.
	StartSave = "start.save"
)

// Portable content transfer routes.
const (
	Import          = "import"
	ImportUpload    = "import.upload"
	ImportPreview   = "import.preview"
	ImportConfirm   = "import.confirm"
	ImportCancel    = "import.cancel"
	ExportLinksCSV  = "export.links.csv"
	ExportLinksHTML = "export.links.html"
	ExportLinksJSON = "export.links.json"
	ExportNotesCSV  = "export.notes.csv"
	ExportNotesHTML = "export.notes.html"
	ExportNotesJSON = "export.notes.json"
	ExportNotesZIP  = "export.notes.zip"
	ExportCatalogs  = "export.catalogs"
	ExportWorkpod   = "export.workpod"
	// ExportArchive downloads the account's whole library as one Linkwy archive.
	ExportArchive = "export.archive"
	// ImportReplace asks whether an archive is to stand in place of the library, and ImportReplaceConfirm
	// puts it there.
	ImportReplace        = "import.replace"
	ImportReplaceConfirm = "import.replace.confirm"
)

// Backup routes name folder settings, archive creation, download and confirmed restore.
const (
	BackupFolder         = "backup.folder"
	BackupNow            = "backup.now"
	BackupDownload       = "backup.download"
	BackupRestore        = "backup.restore"
	BackupRestoreConfirm = "backup.restore.confirm"
)
