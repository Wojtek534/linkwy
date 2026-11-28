# Linkwy — the app

The Go program behind Linkwy: one code base that builds the desktop app and the self-hosted server. It is being built, and today it prints its version.

## What it needs

- Go — `go.mod` names the version, on its `toolchain` line
- `make`, `curl`, and `shasum` or `sha256sum`
- [Air](https://github.com/air-verse/air), for `make watch` only

## Commands

| Command | Does |
|---|---|
| `make run` | Runs the program |
| `make watch` | Runs it under Air, rebuilt on every change |
| `make css` | Compiles `styles/app.css` into `static/css/app.css` |
| `make test` | Runs the tests |
| `make check` | Runs the checks, then the tests |
| `make build` | Builds `build/linkwy`; `VERSION=1.2.3` sets the version it prints |

`make editor`, `make ent-gen`, `make migrate`, `make desktop` and `make image` are named and not built yet: each says what it waits for, and fails.

## Where files live

`layout.toml` is the list: every path of the app has a row there that says what the file is for, who writes it and who may change it. In short:

- `cmd/` — one folder for each command the app builds
- `styles/` — the source of the CSS
- `static/` — what the program serves: its scripts in `js/`, other projects' files in `vendor/`, and the compiled CSS in `css/`
- `build/`, `.tools/` and `tmp/` — built files, fetched tools and scratch; git tracks none of them

A file marked `signed` in `layout.toml` is one of the rules the rest stands on. A change to it is recorded in `signed.toml`.

## Tailwind

The CSS is built by Tailwind's standalone binary, with no Node. The Makefile pins one release and the SHA-256 sum of its binary for each platform. `make css` fetches the binary once into `.tools/` and refuses one whose sum differs. To move to a new release, change `TAILWIND_VERSION` and the four sums together, from the release's `sha256sums.txt`.

## Checks

`make check` runs the tests. On the maintainer's machine it first runs the studio's own checks, for the Go code, the scripts and the layout of the whole repository. They live outside this repository, and `local.mk`, which git ignores, says where.

The pipeline in `.github/workflows/check.yml` runs on every push: `make check`, `go vet`, staticcheck, gosec, govulncheck, a secret scan over every commit and a linter over the workflows.
