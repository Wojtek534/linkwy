# Linkwy

Linkwy is a bookmark manager built for organized work: one place for links and notes, sorted into catalogs by rules, filtered by tags, and gathered into workpods and workspaces for the work at hand.

**This repository holds the new Linkwy, which is being built.** It will be free, open-source software that runs as a desktop app on a Mac or a Windows PC, or as a self-hosted server, and keeps everything in one file its user owns. Nothing is released yet; the app at [linkwy.com](https://linkwy.com) is the earlier version.

## What is here

| Folder | Holds |
|---|---|
| `app/` | The Go program — the desktop app and the server, from one code base |
| `extension/` | The browser extension for Chrome and Firefox |
| `docs/` | The site published at linkwy.com |

Each folder's `README.md` says how it builds. `.github/` holds the pipeline: the workflow that checks every push and builds the desktop app and the server image, the web view probe that is started by hand, and the updater's settings. `layout.toml` names the three folders as the repository's parts and lists what stands outside them; a part that has code keeps a `layout.toml` of its own.

## Licence

Linkwy is licensed under the GNU Affero General Public License v3.0; the text is in `LICENSE`. The licences of the work it carries from others — the Material Symbols and Material Icon Theme icons, the IBM Plex Sans and Lilex typefaces — are in `NOTICE`.
