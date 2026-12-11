# Makefile — every command of the Linkwy app: run, build, test and check.
# Written by: hand.
# Read by: the developer at a terminal, the pipeline (.github/workflows/check.yml) and a session.

# The commit the studio's Go check holds the app from: every Go line changed after it must be clean.
# It is the repository's first commit, so the check holds the whole app.
GO_BASELINE := cc4c685

# The versions of staticcheck and gosec `make lint` runs: the pipeline's own, read from its workflow, so a
# machine and the pipeline hold the code to the same tools. The pipeline sets both in its environment.
WORKFLOW := ../.github/workflows/check.yml
STATICCHECK_VERSION ?= $(shell sed -n 's/^  STATICCHECK_VERSION: *\([^ ]*\).*/\1/p' $(WORKFLOW))
GOSEC_VERSION ?= $(shell sed -n 's/^  GOSEC_VERSION: *\([^ ]*\).*/\1/p' $(WORKFLOW))

# This machine's own settings, in a file git ignores. On the maintainer's machine it sets STUDIO_TOOLS,
# the folder of the studio's checks, which are not part of this repository.
-include local.mk

# The version a build carries; a release sets it from its tag.
ifeq ($(origin VERSION),undefined)
image image-check: VERSION = $(REVISION)
endif
VERSION ?= dev

# Where `make run` and `make watch` keep their data: a folder here that git ignores, so a development build
# never opens the library of an installed Linkwy. A value of LW_DATA_DIR already set is left as it is.
DEV_DATA_DIR := .data

# The port `make run` and `make watch` listen on: one beside the desktop's, so the web app and the desktop app
# run side by side. The desktop's own, which the browser extension looks for, is DESKTOP_PORT.
DEV_PORT := 8456
DESKTOP_PORT := 8455

# The oldest macOS the desktop app runs on: the one Go itself builds for. The system's compiler is told as
# well, or it compiles the window's part for the newest macOS and the linker warns at every build and test.
MACOS_MIN := 13.0
ifeq ($(shell uname -s),Darwin)
export MACOSX_DEPLOYMENT_TARGET := $(MACOS_MIN)
export CGO_CFLAGS := -O2 -g -mmacosx-version-min=$(MACOS_MIN)
export CGO_LDFLAGS := -O2 -g -mmacosx-version-min=$(MACOS_MIN)
endif

# Tailwind's standalone binary: one exact release, fetched once into .tools/ and held to the sum its
# release publishes. To move to a new release, change the version and the four sums together.
TAILWIND_VERSION := 4.3.5
TAILWIND_URL := https://github.com/tailwindlabs/tailwindcss/releases/download/v$(TAILWIND_VERSION)
TAILWIND_HOST := $(shell uname -s)-$(shell uname -m)
ifeq ($(TAILWIND_HOST),Darwin-arm64)
TAILWIND_ASSET := tailwindcss-macos-arm64
TAILWIND_SHA256 := f3f4f5d1727e2b693b8f1c9a1492b5dd87008c86ea286bee1589cb458e6235fc
else ifeq ($(TAILWIND_HOST),Darwin-x86_64)
TAILWIND_ASSET := tailwindcss-macos-x64
TAILWIND_SHA256 := a63702686a3ed048b3135d84a73be49ea9d47f880c9b20e54b3ef60934ad8cdf
else ifeq ($(TAILWIND_HOST),Linux-x86_64)
TAILWIND_ASSET := tailwindcss-linux-x64
TAILWIND_SHA256 := e47695cee3f0d90623a91f3939b08bdee610eb5ad99340adff9d4145b284d6cc
else ifeq ($(TAILWIND_HOST),Linux-aarch64)
TAILWIND_ASSET := tailwindcss-linux-arm64
TAILWIND_SHA256 := ffcd0d21dbd7c605dc12743ff0c0b47debc963c86b399674084c1c8f2c96ecad
endif
TAILWIND := .tools/$(TAILWIND_ASSET)-$(TAILWIND_VERSION)

# Run the program at http://127.0.0.1:$(DEV_PORT), on the development data.
.PHONY: run
run: css
	LW_DATA_DIR="$${LW_DATA_DIR:-$(DEV_DATA_DIR)}" LW_HTTP_PORT="$${LW_HTTP_PORT:-$(DEV_PORT)}" go run ./cmd/linkwy

# Run the program under Air, rebuilt on every change, at the same address and on the same data.
.PHONY: watch
watch: clear-port css
	LW_DATA_DIR="$${LW_DATA_DIR:-$(DEV_DATA_DIR)}" LW_HTTP_PORT="$${LW_HTTP_PORT:-$(DEV_PORT)}" air

# Put a small sample library into the development data, once: catalogs, tags, a workspace with its workpods, a
# link and a note, so the places of the app can be opened before the features that fill them are built.
.PHONY: sample
sample:
	LW_DATA_DIR="$${LW_DATA_DIR:-$(DEV_DATA_DIR)}" go run ./cmd/sample

# Add the fixed 10,000-link and 1,000-note development library, once, without fetching a site.
.PHONY: seed
seed:
	LW_DATA_DIR="$${LW_DATA_DIR:-$(DEV_DATA_DIR)}" go run ./cmd/seed

# Stop a development build an earlier watch left running, which would still hold the port. Only Air's own
# build is stopped, by its path: never another program on the port, and never an installed Linkwy.
.PHONY: clear-port
clear-port:
	@pkill -f '[.]/build/linkwy' 2>/dev/null || true

# Generate Ent's code from ent/schema. Run it after every change to a schema, before `make migrate`.
.PHONY: ent-gen
ent-gen:
	go generate ./ent

# Write the next migration: what takes the migrations so far to ent/schema, as `make migrate name=add_x`.
.PHONY: migrate
migrate:
	@test -n "$(name)" || { echo "make migrate: give the migration a name, as name=add_x" >&2; exit 1; }
	go run ./cmd/migrate diff $(name)

# Renew the migrations' checksums, after a migration was added to by hand.
.PHONY: migrate-hash
migrate-hash:
	go run ./cmd/migrate hash

# Compile the CSS: styles/app.css into static/css/app.css. The program holds the compiled file, so every
# command that builds the program compiles the CSS first.
.PHONY: css
css: $(TAILWIND)
	$(TAILWIND) --input styles/app.css --output static/css/app.css --minify

# Fetch Tailwind's binary under a temporary name, and keep it only when its sum is the pinned one.
$(TAILWIND):
	@test -n "$(TAILWIND_ASSET)" || { echo "make css: no Tailwind binary is pinned for $(TAILWIND_HOST)" >&2; exit 1; }
	@mkdir -p .tools
	curl --fail --silent --show-error --location --output $@.part $(TAILWIND_URL)/$(TAILWIND_ASSET)
	@sum=$$( { sha256sum $@.part 2>/dev/null || shasum -a 256 $@.part; } | cut -d ' ' -f 1 ); \
	test "$$sum" = "$(TAILWIND_SHA256)" || { rm -f $@.part; echo "make css: $(TAILWIND_ASSET) is not the pinned release ($$sum)" >&2; exit 1; }
	@chmod +x $@.part && mv $@.part $@

# Write the reference of the theme API, styles/reference.md, from styles/ and the icon pack. Run it after a
# change to a variable, a hook or an icon; `make check` fails while the file is stale.
.PHONY: theme-ref
theme-ref:
	go run ./cmd/styles reference

# Run the tests; a failing test fails the command.
.PHONY: test
test: css
	go test -count=1 ./...

# Hold the Go code to go vet, staticcheck and gosec, at the versions the pipeline names. The first run on a
# machine fetches the two tools.
.PHONY: lint
lint:
	go vet ./...
	go run "honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION)" ./...
	go run "github.com/securego/gosec/v2/cmd/gosec@$(GOSEC_VERSION)" -quiet ./...

# Check that the theme API's reference is what styles/ gives and that no template writes a colour outside the
# tokens; run the studio's checks, where this machine has them — the briefing, the Go code, the scripts and
# the layout of the whole repository, from its root — then the tests, then `make lint`: what passes here
# passes the pipeline's own job.
.PHONY: check
check: css
	@go run ./cmd/styles reference --check
	@go run ./cmd/styles scan
ifdef STUDIO_TOOLS
	@python3 $(STUDIO_TOOLS)/claude_md_check.py CLAUDE.md
	@python3 $(STUDIO_TOOLS)/go_check.py --root . --since "$(GO_BASELINE)"
	@python3 $(STUDIO_TOOLS)/js_check.py --root .
	@python3 $(STUDIO_TOOLS)/repo_check.py --root ..
else
	@echo "make check: the studio's checks are not on this machine; the tests run alone"
endif
	@$(MAKE) --no-print-directory test
	@$(MAKE) --no-print-directory lint

# Build the program into build/, which git ignores.
.PHONY: build
build: css
	go build -trimpath -ldflags "-X main.version=$(VERSION)" -o build/linkwy ./cmd/linkwy

# The desktop app is built for one system and processor: this computer's, or the ones GOOS and GOARCH name.
# The Windows app builds on any computer; the macOS app builds on a Mac alone, since its window is compiled
# against the system's own libraries.
DESKTOP_GOOS = $(or $(GOOS),$(shell go env GOOS))
DESKTOP_GOARCH = $(or $(GOARCH),$(shell go env GOARCH))
DESKTOP_OUT = build/linkwy-desktop-$(DESKTOP_GOOS)-$(DESKTOP_GOARCH)$(if $(filter windows,$(DESKTOP_GOOS)),.exe)
# A Windows program opens a console unless it is linked as a window's.
DESKTOP_LDFLAGS = $(if $(filter windows,$(DESKTOP_GOOS)),-H windowsgui) -X 'main.version=$(VERSION)'
DESKTOP_CGO = $(if $(filter darwin,$(DESKTOP_GOOS)),1,0)
# The Windows program's icon: go-winres writes the mark of cmd/desktop/winres into a resource go build links,
# its group numbered 3, the number the window loads its icon by. The tool runs for this machine, whatever GOOS the
# build targets. Pinned; added on the owner's word (GO28).
GO_WINRES = github.com/tc-hib/go-winres@v0.3.3

# Production and inspector builds have separate durable bundle paths. The raw production binary
# remains available under its architecture-specific name to the existing CI and packaging targets.
DESKTOP_BUNDLE = build/darwin-$(DESKTOP_GOARCH)/Linkwy.app
DESKTOP_TAGS = -tags production
# Build the desktop app into build/: Linkwy's server, its window and its tray icon in one program.
.PHONY: desktop
desktop: css
	@test -n "$(filter darwin windows,$(DESKTOP_GOOS))" || { echo "make desktop: the desktop app is built for macOS and Windows, not for $(DESKTOP_GOOS)" >&2; exit 1; }
ifeq ($(DESKTOP_GOOS),windows)
	cd cmd/desktop && env -u GOOS -u GOARCH go run $(GO_WINRES) make --in winres/winres.json --arch $(DESKTOP_GOARCH) --out rsrc
endif
	GOOS=$(DESKTOP_GOOS) GOARCH=$(DESKTOP_GOARCH) CGO_ENABLED=$(DESKTOP_CGO) go build -trimpath $(DESKTOP_TAGS) -ldflags "$(DESKTOP_LDFLAGS)" -o "$(DESKTOP_OUT)" ./cmd/desktop
ifeq ($(DESKTOP_GOOS),darwin)
	@mkdir -p "$(DESKTOP_BUNDLE)/Contents/MacOS" "$(DESKTOP_BUNDLE)/Contents/Resources"
	@cp cmd/desktop/Info.plist "$(DESKTOP_BUNDLE)/Contents/Info.plist"
	@cp cmd/desktop/AppIcon.icns "$(DESKTOP_BUNDLE)/Contents/Resources/AppIcon.icns"
	@release=$$(echo "$(VERSION)" | sed -nE 's/^v?([0-9]+[.][0-9]+[.][0-9]+)([-+].*)?$$/\1/p'); \
		if test -n "$$release"; then /usr/bin/plutil -replace CFBundleShortVersionString -string "$$release" "$(DESKTOP_BUNDLE)/Contents/Info.plist"; fi
	@cp "$(DESKTOP_OUT)" "$(DESKTOP_BUNDLE)/Contents/MacOS/Linkwy.new"
	@mv -f "$(DESKTOP_BUNDLE)/Contents/MacOS/Linkwy.new" "$(DESKTOP_BUNDLE)/Contents/MacOS/Linkwy"
	@/usr/bin/codesign --force --sign - "$(DESKTOP_BUNDLE)"
	@/usr/bin/codesign --verify --strict "$(DESKTOP_BUNDLE)"
endif

# Run the desktop app as a development build, with the web view's inspector, on the development data,
# at http://127.0.0.1:$(DESKTOP_PORT): the port the browser extension looks for.
.PHONY: desktop-run
ifeq ($(DESKTOP_GOOS),darwin)
.PHONY: desktop-dev
desktop-dev:
	$(MAKE) desktop DESKTOP_TAGS= DESKTOP_OUT=build/linkwy-desktop-dev DESKTOP_BUNDLE=build/development/Linkwy.app VERSION=dev

desktop-run: desktop-dev
	@dir="$${LW_DATA_DIR:-$(DEV_DATA_DIR)}"; case "$$dir" in /*) ;; *) dir="$(CURDIR)/$$dir";; esac; \
		/usr/bin/open -n -W --env "LW_DATA_DIR=$$dir" "$(CURDIR)/build/development/Linkwy.app"
else
desktop-run: css
	LW_DATA_DIR="$${LW_DATA_DIR:-$(DEV_DATA_DIR)}" LW_HTTP_PORT="$${LW_HTTP_PORT:-$(DESKTOP_PORT)}" go run ./cmd/desktop
endif

# Ask this computer's web view which cookies it keeps on a plain loopback address, and print its answer.
.PHONY: webview-probe
webview-probe:
	go run ./cmd/webviewprobe

# The server image's name, and the platform it is built for: this computer's unless PLATFORM names another.
IMAGE ?= linkwy
REVISION ?= $(shell git rev-parse HEAD)
PLATFORM ?=

# Build the server image as $(IMAGE):$(VERSION). The CSS is compiled first: the image holds what this folder holds.
.PHONY: image
image: css
	docker build $(if $(PLATFORM),--platform $(PLATFORM)) --build-arg VERSION=$(VERSION) --build-arg REVISION=$(REVISION) --tag $(IMAGE):$(VERSION) .

# Run Table 7 against the local image; every project and volume belongs to this test run.
.PHONY: image-check
image-check:
	LINKWY_TEST_IMAGE="$(IMAGE):$(VERSION)" LINKWY_TEST_VERSION="$(VERSION)" LINKWY_TEST_PLATFORM="$(PLATFORM)" LINKWY_TEST_REVISION="$(REVISION)" go test -tags imagecheck -count=1 -timeout 12m -v ./cmd/linkwy -run '^TestServerImage'

# Build the committed note-editor bundle from the exact lockfile, on Node 26 or later.
.PHONY: editor
editor:
	cd editor && npm ci && npm run build

# Check the scripts and editor package through this checkout's configured tools.
.PHONY: check-js
check-js:
	@test -n "$(STUDIO_TOOLS)" || { echo "make check-js: configure STUDIO_TOOLS in local.mk" >&2; exit 1; }
	python3 $(STUDIO_TOOLS)/js_check.py --root .

.PHONY: desktop-installer
desktop-installer:
	$(MAKE) desktop GOOS=windows GOARCH=amd64
	makensis cmd/desktop/installer.nsi
