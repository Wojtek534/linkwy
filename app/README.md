# Linkwy — the app

The same Go code builds the Linkwy desktop app and the self-hosted server. The desktop app opens a local library in its own window. The server serves account-scoped libraries over HTTP. Both include the database migrations, templates, styles, icons, fonts and scripts.

## What it needs

- Go — `go.mod` names the version, on its `toolchain` line
- `make`, `curl`, and `shasum` or `sha256sum`
- [Air](https://github.com/air-verse/air), for `make watch` only
- A Mac with Apple's command line tools, for the macOS app only; the Windows app builds on any computer
- Docker, for `make image` and `make image-check`

## Commands

| Command | Does |
|---|---|
| `make run` | Runs the program at `http://127.0.0.1:8456`, on the development data in `.data/` |
| `make watch` | Runs it under Air, rebuilt on every change; a build an earlier watch left running is stopped first |
| `make sample` | Puts a small sample library into the development data, once: catalogs, tags, a workspace with its workpods, a link and a note |
| `make ent-gen` | Generates Ent's code from `ent/schema/` |
| `make migrate name=add_x` | Writes the next migration into `ent/migrate/migrations/` |
| `make migrate-hash` | Renews the migrations' checksums after a hand edit |
| `make css` | Compiles `styles/app.css` into `static/css/app.css`; every command that builds the program runs it first |
| `make theme-ref` | Writes `styles/reference.md` and the new-theme starter `data/theme-template.css` from `styles/` and the icon pack |
| `make test` | Runs the tests |
| `make check` | Checks the reference and the templates' colours, runs the other checks, then the tests |
| `make build` | Builds `build/linkwy`; `VERSION=1.2.3` sets the version it prints |
| `make desktop` | Builds the desktop app into `build/`, for this computer or for the `GOOS` and `GOARCH` given |
| `make desktop-run` | Runs the desktop app as a development build, on the development data |
| `make desktop-installer VERSION=1.2.3` | Builds the Windows amd64 app and its per-user installer in `build/`. Requires `makensis` on the build machine. |
| `make webview-probe` | Asks this computer's web view which cookies it keeps on a loopback address |
| `make image` | Builds the server image, tagged with the current commit by default; `PLATFORM=linux/arm64` builds it for another processor |
| `make image-check` | Starts the local image identified by `IMAGE` and `VERSION`, checks Compose, runtime, backup and restore, and anonymous access |

`make editor` installs the exact lockfile in `editor/` and builds the committed Markdown and CSS editor bundle. It needs Node 26 or later and npm; Go builds and tests use the committed bundle and need no Node. The editor uses a shadow root and constructed stylesheets under the existing content policy. Rebuild the bundle after changing its source, then update its SHA-256 in `static/static_test.go`.

## First server administrator

Set `LW_EDITION=server` and use the same `LW_DATA_DIR` for the server and its operator commands. Before enabling the reverse proxy, start the server with `LW_HTTP_HOST=127.0.0.1` and open `http://127.0.0.1:8080/` on the host (use your configured HTTP port if different). An unused installation opens the first-admin form. An SSH tunnel to that loopback listener also works. Setup closes as soon as the first account is created.

Alternatively, run `linkwy admin` in a terminal on the host. On an empty installation it creates the first admin. On a configured installation choose `password` to replace an active administrator’s password and clear its sign-in lock, or `factor` to remove its authenticator and recovery codes. Both recovery actions end that account’s sessions. A password reset keeps the enrolled authenticator. A factor reset requires enrolment again. The command hides terminal input.

## Signing in to the server

Open the server over HTTPS and sign in with your email and password. A temporary password can be used once. Choose your permanent password in the same browser before continuing. Administrators then enrol an authenticator using the setup key or the app link. Enter its six-digit code and save the ten recovery codes somewhere private. Each recovery code works once. A subsequent sign-in accepts an authenticator code or a recovery code.

Members can enable an authenticator under **Settings › Account**. A recent sign-in is required to change a password or manage an authenticator. Changing a password or an already signed-in account’s authenticator signs the account out on every device. The account menu includes **Sign out**.

### Managing server accounts

Open **Admin › Users › Make account**, choose a member or administrator role, and give the generated temporary password to the recipient privately. Linkwy shows it once. To replace a lost password, open the named account and choose **Reset password**. **Reset authenticator** removes its recovery codes and requires enrolment at the next sign-in, including for members.

**Revoke sessions** ends completed and pending sign-ins. **Deactivate account** also revokes API keys and records the deactivation date. The last active administrator can leave or become a member once another active administrator has enrolled an authenticator.

### Deletion and retention

On a server, **Settings › Account › Delete account** starts a seven-day cancellation period. Account shows the UTC deadline and the cancellation button. At or after that deadline the daily job deactivates the account and revokes sessions and API keys. If it has become the last enrolled administrator, the job cancels the request and keeps it active.

Thirty days after actual deactivation, Linkwy removes the account, its library and private files, and its managed daily archives in the configured server backup folder. The server checks for overdue work at startup and retries incomplete cleanup. Keep the backup volume mounted at its configured path so the job can reach those archives.

## Tasks monitor

Open **Admin › Tasks** to inspect running, upcoming, succeeded and failed Backlite jobs. The desktop local user and signed-in server administrators can open task details. Completed jobs retain queue, timing, outcome and attempt metadata for seven days. The monitor renders these fields in Linkwy’s admin layout and excludes job payloads. Set `LW_METRICS_ENABLED=true` to expose task counts by state at the guarded `/metrics` endpoint.

## Where files live

`layout.toml` is the list: every path of the app has a row there that says what the file is for, who writes it and who may change it. In short:

- `cmd/` — one folder for each command: `linkwy`, the program; `desktop`, the same program with a window and a tray icon; `migrate`, `sample`, `styles`, `trusted` and `webviewprobe`, a developer's tools; and `internal/server`, the start and stop of the server that `linkwy` and `desktop` share
- `Dockerfile` and `.dockerignore` — the server image
- `config/` — the settings: the defaults in `config.yaml`, built into the program, and the code that reads them
- `ent/` — the data layer: `schema/` is written by hand, one file an entity; `migrate/migrations/` holds the migrations; the rest is generated by Ent and never edited
- `pkg/` — the program's packages: `domain` for its own types, rules and errors; `adapter` for the interfaces a handler or a service sees a store by; `repository` for Ent's queries behind them, each scoped to its user; `services` for the container and what it builds once; `middleware` for what every request passes through; `handlers` for the routes, their one table and the error handler; `tasks` for the queue and the schedules; `webcomponents` for the Go type of each component and the form builder; `form` for reading and checking what a form sent; `htmx` for the event an answer sends its page; `funcmap` for the functions a template calls; `logx` for the log; `tests` for what the tests share
- `templates/` — the templates, built into the program: `layouts/`, `pages/`, and `components/`, one file a component
- `styles/` — the source of the CSS: `tokens/`, `base/` and `components/`, entered through `app.css`; `reference.md` is written from them
- `static/` — what the program serves, built into it: its scripts in `js/`, other projects' scripts in `vendor/`, the font in `font/`, and the compiled CSS in `css/`
- `data/` — what Linkwy ships with: the built-in icon pack in `icons/linkwy/`, the list of trusted sites in `trusted/`, and the themes that ship with it in `themes/`, a folder a theme
- `build/`, `.tools/`, `.data/` and `tmp/` — built files, fetched tools, a development run's data and scratch; git tracks none of them

A file marked `signed` in `layout.toml` is one of the rules the rest stands on. A change to it is recorded in `signed.toml`.

## Data

Linkwy keeps everything in one SQLite file, `linkwy.db`, in its data folder: the system's folder for an application's data on the desktop, `/data` on a server, or wherever `LW_DATA_DIR` says. `config/config.yaml` lists every setting; a variable named `LW_` and the key overrides it.

At each start the program compares the file with the migrations built into it. A file written by a newer Linkwy stops the start and is left untouched. A file that needs a migration is first copied to `linkwy.db.bak-{its version}`, then migrated, each migration whole or not at all.

To change the data model: edit `ent/schema/`, run `make ent-gen`, then `make migrate name=…`. The migration is written from the difference between the migrations so far and the schema. The full-text index and its triggers are not Ent's: they are written by hand at the end of a migration, followed by `make migrate-hash`. A migration that has been released is never edited.

## Requests

Every route stands in one table, each row with its guard: public, open — the program's own files and its two public texts, which take no cookie — signed in, admin or API key. The router refuses to be built with a route that names no guard, so the program does not start with one. A handler type lists its rows in `Routes`; `pkg/handlers/router.go` gives each row the middleware of its guard.

Every request passes, in this order: the recovery from a panic; its identifier and logger; the security headers, with a content security policy that runs scripts by nonce alone; on the desktop, a check that the request is addressed to the program's own loopback address; the rate limit; a limit on its body — 1 MB, or the size its row names: an archive's 5 MB (`Upload`), a stylesheet's (`Stylesheet`) or an import's 50 MB (`Import`), the first and the last with 64 KB of form around the file; then, for a route that takes a cookie, the session's user and the forgery check. A failed request ends in one error handler, which logs the cause and sends the client a plain sentence with the request's identifier.

The two files' sizes are settings, `upload.appearance_mb` and `upload.import_mb`: `LW_UPLOAD_APPEARANCE_MB`, 1 to 64, and `LW_UPLOAD_IMPORT_MB`, 1 to 2048. A route that takes an import is also given ten minutes to receive its body and one more to answer, through the request's own deadline, where every other request's body has the server's 30 seconds.

A file to import waits between its preview and its import in `uploads/` of the data folder, which nothing serves (`pkg/services/uploads.go`). `KeepFile` reads the form part by part, so the file goes from the connection into the store and into no temporary folder; it stands there under the account's UUID and 128 random bits, with nothing of its sender's name but a plain ending. An upload is found for its own account alone and taken once, by a rename, so of two requests one imports it. An account has four waiting at most, and a file an hour old is removed, at the start and every hour. The store checks nothing of what a file holds: its reader does.

The log is text on the desktop, on the terminal and in `logs/` of the data folder, one file a day with seven kept; a server writes JSON lines to standard output. A field whose name marks it as a secret is written without its value.

## Appearance

Themes can set `--font-interface`, `--font-text` and `--font-monospace`. The shipped themes try their preferred installed font first. Interface and text then try Segoe UI, Helvetica Neue, Roboto, Noto Sans and Arial; monospace tries Consolas, Menlo, Monaco, DejaVu Sans Mono and Liberation Mono. IBM Plex Sans and Lilex are the bundled fallbacks. A theme that prefers either bundled font keeps it first. No additional fonts are downloaded. Text follows the interface font unless the user sets a separate text font. A theme that omits typography inherits Linkwy’s defaults, IBM Plex Sans for interface and text and Lilex for monospace. The account’s font settings load after the theme and override its choices.

How an account looks is one row, `UserAppearance`: the mode, the theme, the quick settings, the snippets switched on and the icon pack. The files stand in the data folder — `themes/{Name}/` with a `manifest.json` and a `theme.css`, `snippets/{name}.css`, `icons/{pack}/` — and on a server a user's own in the same three folders under `users/{uuid}/`. `pkg/services/appearance_store.go` reaches every one of them through a root opened on its folder, by a name checked first, so no name and no link leads out of a folder.

A page links, after `css/app.css` and in this order, the theme's stylesheet, the quick settings' and each snippet switched on; none stands in a cascade layer, so each wins over the app's five and a later one over an earlier. They are served from `/appearance/…` (`pkg/handlers/appearance_files.go`) to their own user alone, by a fixed list of seven kinds of file, and nothing is printed into a page: the content security policy stays as it is. Each address carries the stamp of its file, so a browser keeps it until the file changes; on the desktop a page asks `/appearance/stamp` every two seconds while it is in view (`static/js/appearance.js`) and loads its stylesheets again when a file was saved under it. `<html>` is printed with the account's mode, which `static/js/mode.js` settles where the account follows the device and sends back when the Mode control changes it.

Settings › Appearance saves the account’s mode, theme and five quick settings. Manage themes lists shipped, shared and own themes, with archive installation, creation and removal after confirmation. Create theme starts from the embedded semantic colours generated by `make theme-ref`, selects the new theme and opens its CSS editor. CSS autosaves carry a version stamp: a stale save returns 409, a refused stylesheet returns 422 with the scanner’s line, and neither replaces the saved file. Saving refreshes the account’s stylesheet links on both editions; the fallback Save form works without JavaScript. Shipped and shared themes open read-only in user settings. On a server, `/admin/appearance/themes` installs and removes shared themes behind the admin guard.

CSS snippets are owned `.css` files listed in Appearance, with a switch, Edit CSS and a removal confirmation. Enabled files load after the theme and quick settings, in their saved order; Move up, Move down and drag update that cascade. Inactive files follow by name. The existing limit is 50 enabled snippets. New snippet opens an empty, disabled file in the CSS editor; the same scanner and version check protect saves, and enabled changes apply behind the editor. Reload rereads files added or removed in an outside editor. Without JavaScript, Apply submits a switch and Save keeps the source.

The Icons section selects the account's interface pack, installs `.zip` packs and confirms removal. Server admins can manage shared packs at `/admin/appearance/icons`; personal files stay account scoped. Catalog and tag forms use the existing folded icon picker beside the colour control, with all installed drawings and browser recents, or one emoji. Unknown or removed drawings show the object's kind icon. The chosen icon follows catalogs through the sidebar, heading, child cards, order rows and tabs, and tags through their sidebar, heading and tabs. Workspace and workpod form integration waits for those features' forms.

Icon validation uses the Unicode 17.0 emoji property ranges without a runtime dependency. Joined emoji, flag pairs, modifiers and keycaps count as one choice; adjacent emoji are refused. Drawing names follow the icon core's syntax and the schema's 100-byte limit. The Unicode notice is in `NOTICE`.

The shipped themes contain 13 variants from seven MIT-licensed families, and Peak Warden, the studio’s own Classic palette. Their source URLs, read date, original colours, role mappings and licence review are recorded in `data/themes/sources.json`; the full attribution and notices of the seven families are in the repository’s `NOTICE`. Each of the 13 changes one mode only, and the other keeps Linkwy’s defaults; Peak Warden styles both, one mapping each. The palette test in `make check` verifies every declaration against its published source colours and checks text, accent, status, code, focus and control-border contrast.

| Family | Licence | Kept variants | Dropped variants |
|---|---|---|---|
| Catppuccin | MIT | Latte, Frappé, Macchiato, Mocha | — |
| Dracula | MIT | Dracula | — |
| Nord | MIT | Nord | — |
| Gruvbox | MIT | Light, Dark | — |
| Solarized | MIT | Dark | Light: no published chromatic accent reaches 4.5:1 on its default surface |
| Everforest | MIT | Dark | Light: no published chromatic accent reaches 4.5:1 on its default surface |
| Rosé Pine | MIT | Rosé Pine, Moon, Dawn | — |

A theme, a snippet and an icon pack are files a stranger wrote, and three parts read them. `ScanCSS` (`pkg/services/css_scan.go`) refuses a stylesheet that could ask another address — an `@import`, a `url()` that is not a file beside it or a `data:` font or image — when it is installed, saved and served. `ReadZip` (`pkg/services/zip_read.go`) unpacks an install in memory under its limits: the setting's 5 MB, 200 entries, 100 to 1, one folder deep, no link. The stylesheet of the quick settings is written from five checked values (`pkg/domain/appearance.go`). A theme's swatch takes three colours from the theme's stylesheet, and only where each is a plain hexadecimal colour (`pkg/services/theme_swatch.go`); they reach a page as `/appearance/swatches.css`, which a page that shows themes links. A pack's drawing passes `CleanSVG` (`pkg/services/svg_clean.go`) when the pack is installed and again when its folder is loaded, so one put there by hand is cleaned too: the shapes and their drawing attributes are kept from a list, and a script, a style, a link, a picture from elsewhere, a handler and every address but `#id` are dropped; a document type is refused. No script runs from a theme, a snippet or a pack.

## Links

A link is saved from its address alone (`pkg/services/links.go`): the address is normalized, checked, kept, and its page is fetched by a task of the queue, which fills in the title, the description, the first heading and the site's icon. What its user has written of a link a later fetch leaves alone. The same address is saved once for each user.

Every request Linkwy sends out goes through one fetcher (`pkg/services/fetch.go`), which refuses an address by the computer it resolves to at the moment it connects, so a name that changes its answer or a redirect gains nothing: never a link-local address or a cloud's own; on a server never its own computer or a private network; on the desktop only the app's own port. It waits 15 seconds, follows 10 redirects and reads 2 MB. No test calls a live site.

A site on the built-in list of trusted sites (`data/trusted/sites.txt`) is not checked further. `go run ./cmd/trusted ranking.csv > data/trusted/sites.txt` renews the list from a ranking of sites, one `rank,site` a line. With a Safe Browsing key of the user's own, set on *Settings › Services* and stored sealed under `linkwy.key`, any other address is asked of Google's Safe Browsing before it is saved, and a reported one is not saved; a check that cannot be made stops nothing. `CheckMany` checks the addresses of a file at once, 500 a request, the most the lookup takes; a report it cannot match to the letter refuses every address the file holds of that site. The same page switches on Google's icon service for a site that gives no icon of its own. An icon is kept once for its site and served from `/icon/{uuid}` as the type its bytes are, under a policy that lets it run nothing; an SVG icon is not kept.

A list shows 50 rows a page in the order its address names (`?sort=`), with its counts beside the heading. *Selected* acts on the ticked rows — fetch again, or delete, which asks first — through `static/js/bulk.js`; opening a link from its page or its pane is recorded through `static/js/used.js`.

## The archive

*Export everything* in *Settings › Import & export* downloads an account's whole library as one `.zip`, the Linkwy archive (`pkg/domain/archive.go`): a manifest with the format's number, the program's version and the count of each kind; a JSON file for the links, the notes, the catalogs, the tags, the rules, the workpods, the workspaces, the pins and what the account chose; each note's Markdown as `notes/{uuid}.md`; the icons of its links' sites; and its own themes, snippets and icon packs as the folders they are. It holds the Trash, and no secret and no path of one computer: no key, no backup folder. Every object stands under its UUID and names the others by theirs. The format is number 1, and a format once released is read by every later Linkwy; one that is newer than the program is refused.

The import's form reads an archive as one more kind of file. `ReadArchive` (`pkg/services/archive_read.go`) reads it whole and checks it to its end before anything is written: it counts the entries, the bytes unpacked and their ratio to the packed size, holds each file to the most its kind may hold, refuses a name an archive does not carry, a link, a device and a climbing path, reads every JSON file strictly, and then checks every record as a form checks it, every reference, and the catalogs' tree. An archive goes into an empty library only: one write transaction finds the library empty or refuses, so two imports at once cannot both pass, and writes everything or nothing. Where the library holds anything the preview offers *Replace this library*, which asks on a page of its own and empties the library inside the same transaction; the desktop first copies the database aside as `linkwy.db.bak-{day and time}` in the data folder. An object keeps its UUID where no row holds it; a link's trusted mark is worked out again; with a Safe Browsing key every address is asked first and a reported link is left out; the page of a link the archive has no title of is fetched. The desktop keeps the archive's icon of a site that has none, by what its bytes are; a server keeps none and fetches the site's own, since a site's icon is every account's. The themes, the snippets and the icon packs pass their own installers after the commit, and one that is refused is named in the result.

`linkwy backup {file}` copies the whole database — every account — to a file while the server runs, as one moment had it, and never over a file that is there; `linkwy.key` is not in the copy and is kept apart from it. `linkwy restore {file}` refuses while a Linkwy answers on the port its settings name, checks the file as a Linkwy database no newer than the program, sets the database that stands aside as `linkwy.db.bak-{day}` with its write-ahead log, and copies the file into its place.

## Workpods

Workpods are ordered collections of links, notes and private headers. `/workpod` lists them with counts; `/workpod/new` and each workpod’s `/edit` form ask for its name and colour. Links and notes can join several workpods through their panes, row menus or Selected → Add to workpod. Each workpod uses the three library display modes and detail pane, with a folded drag order and Move up/Move down controls. Removing an item preserves it in the library; removing a header confirms permanent deletion. Open all links opens the listed link addresses in separate tabs and reports blocked tabs; its button stays hidden without scripts. Workpod deletion keeps its documents and memberships for restoration from the Trash.

## Workspaces, pins and the first run

Workspaces put reusable workpods on an ordered board. Cards have six widths, their own colour and line limit, and a link to the remaining lines. Arrange supports drag and keyboard moves. Workspace forms also order the sidebar’s boards; removing a card keeps its workpod.

All five object kinds can be pinned. Pinned places follow Unsorted in the sidebar, six shown initially. The Dashboard has bounded pinned-link, pinned-note, recently-used and recently-added panels plus visible pinned place groups. Customize orders and hides groups. Pins of deleted targets stay hidden until restoration.

The Trash lists deleted objects and their expiry dates. Single deletion offers Undo for six seconds, held while hovered or focused. Restore preserves memberships; permanent deletion asks first and clears orphan-prone headers, pins and catalog rules. Each day at 03:00 the scheduler permanently removes objects deleted at least 30 calendar days earlier.

A fresh library opens on standalone `/start`: welcome, folded catalog choices, then tags, with its own progress and reachable phone actions. Embedded templates are validated at startup and applied with their rules in one transaction. Starting empty clears the first-run flag without creating anything. The creator stays reachable from Import & export; repeated applications reuse matching objects and rules.

## Pages

A page of the app stands in `templates/layouts/app.gohtml`: the sidebar beside it, and under it the line that links linkwy.com's pages. A handler reads once what the sidebar lists of its user — the catalogs, the workspaces with their workpods, the tags — builds the page's head and body, and prints both through the `shell` of `pkg/handlers/shell.go`, which marks the open page's place. The admin area's pages take the same layout with the area's own sidebar, and stand behind the admin's guard. `/` leads to All items, `/settings` and `/admin` to their first pages.

A page that lists links and notes — All items and its filters, Unsorted, a catalog's and a tag's items — carries the library bar over its list and the detail pane's column beside it. The bar sets the list's display mode, Headlines, List or Cards, which is an attribute of the list that its stylesheet reads, so the same rows serve all three; *Details* shows or hides the pane's column, and a row opens its item there. The *Add* menu leads to one page for each thing it makes, and *Import* to its page of Settings.

Below 768 px the sidebar is a drawer: the top bar's button opens it over the page, what stands beside it is out of reach while it is open, and its own button, a press beside it or Escape closes it. A bar at the screen's foot holds *Library*, *Dashboard*, *Add*, *Catalogs* and *Workspaces*; the last two open the drawer on their groups. The admin area has the drawer alone. Where no script runs, the sidebar stands over the page instead.

Every page has one H1, which its title repeats, and sends `noindex`; a server answers `/robots.txt` by keeping every crawler out. An address that names an object finds it for its own user alone and never in the Trash, and answers 404 otherwise. Until its feature is built a place answers as its frame: its heading, its trail and tabs where it has them, and the words that say what belongs here.

On its first start the program makes a key, `linkwy.key`, beside the database; it encrypts what Linkwy stores for later use and is never part of the database or a copy of it. Keep it with your backups of the folder: without it those values cannot be read.

## The desktop app

`cmd/desktop` opens the local library in WebKit on macOS or WebView2 on Windows. The desktop app uses `127.0.0.1:8455`. Launching a second copy brings the existing window forward. Closing the window hides it. In the tray, *Open* shows the window, *Open in browser* gives the default browser a single-use link valid for one minute, and *Quit* stops the app. The tray also opens the data folder or daily log and can write a backup to the folder selected in *Settings › Import & export*. *Settings › Services* controls start at login and daily update checks. Both default to off.

The desktop app uses Wails 3, pinned in `go.mod`, and targets macOS 13 or later. On a Mac, `make desktop` builds `build/darwin-arm64/Linkwy.app` or `build/darwin-amd64/Linkwy.app` with Wails’s `production` tag. Open the bundle to launch Linkwy. The architecture-specific raw executable remains in `build/` for CI. `make desktop-run` launches `build/development/Linkwy.app` with the inspector and development data. `make desktop-dev` builds that bundle without opening it.

The Mac login item records the bundle’s executable as Linkwy. When Start at login is already enabled, opening the bundle updates an older registration to its current location. A development login item keeps its development data directory. For browser development, `make run` and `make watch` use a development data directory and port 8456. [Wails](https://wails.io)

`make webview-probe` opens a small window on a loopback address, sets one cookie of each kind and prints which of them the web view sent back, for `127.0.0.1` and for `localhost`. Web views differ in whether they keep a `Secure` cookie from a plain `http://127.0.0.1`, and the answer decides the attributes the desktop's cookies carry.

## The server image

`make image` builds the image from the `Dockerfile`: the program compiled in a Go image, then copied alone onto a base with no shell and no package manager. Both bases are pinned to a digest. The image runs as the user 65532, keeps everything in the volume `/data`, listens on port 8080 and is the server edition; every other setting is an `LW_` variable. Its health check is the program's own `linkwy health`, which asks the running server on its loopback address.

Run `make image` followed by `make image-check` to test the local build. Both use the current commit for the version unless you supply `VERSION` to both targets. For a deployment, set `LINKWY_IMAGE_DIGEST` to the 64 hexadecimal digits of the published image digest and run `docker compose up -d` from the repository root. The Compose service uses a read-only root and publishes its port on loopback for the host’s HTTPS proxy.

Behind that proxy every request arrives from the proxy's address, so sign-in failures and the rate limit would count every visitor as one. Set `LW_HTTP_TRUSTED_PROXIES` to the address, or the CIDR range, the proxy connects from, comma-separated for several, up to 16: `docker network inspect` shows the gateway of the Compose network. A request from a named proxy is counted by the nearest address in its `X-Forwarded-For` header that is no named proxy; every other request by its connection. Loopback and private addresses are believed only when named. The desktop believes no header.

## Styles

Every colour, size and radius is a CSS variable, in three tiers on the Peak Warden Color Standard's grammar: the raw colours in `styles/tokens/primitives.css`; the colours by their role in `semantic.css`, once for Linkwy Light and once for Linkwy Dark; and each component's own, in the component's file. `scales.css` holds type, space, shape, icons and motion; `objects.css` the thirteen colours an object can carry, set on the markup as `data-color`. The dark mode is the class `theme-dark` on `<html>`, never a `dark:` variant.

The stylesheet is in layers — `tokens`, `base`, `components`, `utilities` — so a user's theme, loaded after it and outside any layer, wins with no `!important`. Tailwind places and never paints: its reset and its utilities for layout are taken; its palette and scales are not, and the only colour utilities are the semantic ones, as `bg-surface`. A component is one class, `lw-…`, with its variant, size and parts as `data-` attributes, and its states are the platform's own: `:hover`, `:disabled`, `aria-busy`, `aria-invalid`.

A component is three files of one name: `templates/components/button.gohtml` defines the markup, `pkg/webcomponents/button.go` the Go type it is printed from, and `styles/components/button.css` its look. A page prints one with `{{ template "button" .Data.Save }}`. `http://127.0.0.1:8456/dev/components`, in a development build only, shows every component in every state, in Linkwy Light and Linkwy Dark. Written so far, the controls and the forms: the button, the link, the field, the text area, the select, the combobox, the autocomplete, the file upload, the checkbox, the switch and the form. And what opens over the page or reports to it: the dropdown and its menu, the dialog, the confirm, the message and the toast. And what gives a page its structure: the heading with its trail, the tabs, the section, the panel, the card, the fold, the badge, the key and value, the table, the pagination, the empty state and the loading state. And the lists: the item list and its rows in Headlines, List and Cards, the detail pane, the picker, the drag order, the tag row and the rules list. And the shell's parts: the sidebar, in its app and admin variants, the bottom bar, the search palette, the mode control, the clipboard and the colour picker. And the workpods: the workpod card, on a workspace's board or as a row of All workpods, and the board that holds the cards, arranged as a drag order on demand. And what the four drawings chosen on 29 November ask: the icon picker, the note in its reading and editing views with its Markdown view and the editor's frame, and the creator of the first run. Linkwy's mark is printed by `templates/components/mark.gohtml`, its light file or its reverse one by the mode of the part of the page it stands in.

A form is declared as a struct. Its tags say what each field is — `form` its name, `label` its words, `validate` its rules, `kind` its control — `form.Submit` reads and checks what was sent, and `webcomponents.NewForm(…).From(…)` builds the form from the same struct, with each error beside its field, all of them listed at the top and the first in focus. A form's action is never disabled.

The page's one module, `static/js/app.js`, brings in what makes a component work in the browser: `choice.js` puts a search over a combobox's select and lets an autocomplete's suggestion be taken, `busy.js` marks the button that sent a form, `clipboard.js` copies a value, `creator.js` ticks a group of templates and keeps the count, `iconpicker.js` makes an icon picker follow its form's colour, shows the icon or the emoji chosen in its fold and its preview, and keeps the icons last chosen in the browser, `dropdown.js` holds an open dropdown's panel to the window, so that a box that scrolls cannot cut it off, and closes it on a press elsewhere, `library.js` opens an item in the detail pane from its row at desktop width and closes it, `menu.js` gives a menu its keys, `mode.js` shows the page in the mode chosen, `note.js` swaps a note's views with Ctrl+E or ⌘E, `palette.js` opens the search with ⌘K or Ctrl+K and walks its results, `picker.js` filters a picker, `sidebar.js` opens a tree's levels and folds the sidebar, `sortable.js` lets a pointer drag an item of a drag order by its handle, `dialog.js` opens a dialog from the button that names it and closes it from its own, and `toast.js` shows a toast. Without a script a combobox is a select, an autocomplete a text field, and a dropdown still opens: it is a `details` element.

A component that holds others — a section, a panel, a card, a fold — takes them as parts: `panel.Add(webcomponents.KindTable, table)`, each part printed by the template its kind names, through `templates/components/part.gohtml`. A page that writes such a body itself prints `{{ template "panel-start" .Data.Pinned }}`, its own markup, then `{{ template "panel-end" .Data.Pinned }}`. A page's views are tabs, each a link to its view's address, so the open one is kept in the address. A block that shows data has four states: filled, empty and failed, which are the empty state's two kinds, and loading.

A link's or a note's row is one model, `webcomponents.Row`, which the list prints in its display mode; at phone width every mode is one compact list, and a row's name leads to the item's page. A drag order sends the ids of its items in their new order through a form beside it, and each item's menu moves it with *Move up* and *Move down*, for a keyboard and a phone.

What the browser keeps — the sidebar's open levels and its fold, the mode, the display mode of each list's source, whether the detail pane is shown — it keeps in its local storage through `storage.js`, and a browser that keeps nothing still works. Each is applied when the page's script runs. The app's layout asks the browser to hold the first drawing for that script, with `blocking="render"`; a browser that does not know the attribute shows the page as the server printed it for an instant first: Linkwy Light, the sidebar unfolded, the list in Headlines.

A toast is sent with an answer, never written by a script's own words: a handler calls `htmx.Trigger(ctx, webcomponents.ToastEvent, toast)`, htmx hands the event to the page, and `toast.js` fills the page's one pattern with it. An action that can be undone runs at once and offers *Undo* in its toast; one that cannot asks once, in a confirm that names the object. A toast has no kind for a failure: what went wrong is said in its place, by a message or beside its field. A dialog is for one short task, a form of a field or two; a press outside closes a confirm and never a dialog, so nothing typed is lost; at phone width both take the full width.

Two checks hold this, both in `make check`. `go run ./cmd/styles scan` fails on a fixed palette class, a colour written in place or a `dark:` colour variant in `templates/` or `pkg/webcomponents/`. `go run ./cmd/styles reference --check` fails when `styles/reference.md` is not what the stylesheet gives: after a change to a variable, a hook or an icon, run `make theme-ref`.

## Icons, font and scripts

The built-in icons are files in `data/icons/linkwy/`, printed inline by a template's `icon "plus"`: Material Symbols for actions, controls, states and places, drawn in the text's colour; Material Icon Theme for kinds — a catalog, a note, a link, a tag, a file — in their own colours; the components' own marks and the Linkwy mark, drawn by Linkwy; `origins.json` names where each drawing comes from, and the program refuses to start with a file that is anything but a plain drawing. An installed pack is `icons/{pack}/` in the data folder, a `manifest.json` beside its SVG files (`pkg/services/icon_packs.go`): the pack an account uses is laid over Linkwy's own, which draws whatever the pack lacks, and the drawings of every other installed pack stand behind them, so an object may carry an icon of any. The renderer keeps one set of the templates for each pack in use and a request prints with its account's (`pkg/services/renderer.go`). An object's icon is a drawing's name or one emoji, which `icon` prints as text in the icon's box; `IconChoice` reads the two from an icon picker's form. IBM Plex Sans stands in `static/font/` in three weights and an italic, and Lilex, for code and figures, in two.

A page's files are addressed as `/static/{tag}/…`, where the tag is taken from the files themselves: an address changes exactly when a file does, so a browser keeps what it has. A template asks for one with `static "css/app.css"`, and for a route's address with `route "home"`.

The scripts in `static/vendor/` are other projects' own builds, never edited by hand. `editor.min.js` is the reproducible exception: `make editor` builds our editor entry point and its pinned CodeMirror dependencies. A test holds each file to its sum; to move to a new release, replace the file from the package's `dist/` and change the sum in `static/static_test.go` and the row here.

| File | Package | Release | Licence |
|---|---|---|---|
| `editor.min.js` | `codemirror`, `@codemirror/lang-markdown`, `@codemirror/lang-css` | 6.0.2 / 6.5.3 / 6.3.1 (esbuild 0.28.2) | MIT |
| `htmx.min.js` | `htmx.org` | 2.0.11 | 0BSD |
| `alpine-csp.min.js` | `@alpinejs/csp` | 3.17.5 | MIT |
| `alpine-persist.min.js` | `@alpinejs/persist` | 3.17.5 | MIT |
| `alpine-sort.min.js` | `@alpinejs/sort` | 3.17.5 | MIT |
| `alpine-focus.min.js` | `@alpinejs/focus` | 3.17.5 | MIT |
| `alpine-collapse.min.js` | `@alpinejs/collapse` | 3.17.5 | MIT |
| `alpine-anchor.min.js` | `@alpinejs/anchor` | 3.17.5 | MIT |
| `alpine-intersect.min.js` | `@alpinejs/intersect` | 3.17.5 | MIT |

Every script runs by the response's nonce and nothing is evaluated: htmx has its evaluation switched off, and Alpine is its build for a strict content policy, so a component's logic stands in a module of `static/js/` and the markup only names it. A plugin and a module of the app stand before Alpine in the page, since each waits for Alpine's start. `http://127.0.0.1:8456/dev/scripts`, in a development build only, sets every script to work under the page's policy and says whether each did.

## Tailwind

The CSS is built by Tailwind's standalone binary, with no Node. The Makefile pins one release and the SHA-256 sum of its binary for each platform. `make css` fetches the binary once into `.tools/` and refuses one whose sum differs. To move to a new release, change `TAILWIND_VERSION` and the four sums together, from the release's `sha256sums.txt`.

## Checks

`make check` runs the tests. On the maintainer's machine it first runs the studio's own checks, for the Go code, the scripts and the layout of the whole repository. They live outside this repository, and `local.mk`, which git ignores, says where.

The pipeline in `.github/workflows/check.yml` runs on every push, and once a week on `main`: `make check`, `go vet`, staticcheck, gosec, govulncheck, a secret scan over every commit and a linter over the workflows. It also builds the desktop app for macOS on both processors and for Windows — with the analysers run again on the desktop's code as each system builds it — and keeps each build for a week; and it builds the server image for both processors, starts it and waits for its health check. `.github/workflows/webview.yml` runs the web view probe on macOS and Windows when it is started by hand.

`make seed` adds a fixed development library of 10,000 links and 1,000 notes for the desktop local user, with a catalog and tag to exercise source filters. It uses reserved `.invalid` addresses and queues no fetches. Repeating it preserves the existing seed. Like `make sample`, it uses `LW_DATA_DIR` or the ignored `.data` folder. The ordinary `make check` includes the 11,000-item speed test: every source and sort, counts, palette queries and source queries must each finish within 200 ms.
