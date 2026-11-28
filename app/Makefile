# Makefile — every command of the Linkwy app: run, build, test and check.
# Written by: hand.
# Read by: the developer at a terminal, the pipeline (.github/workflows/check.yml) and a session.

# The commit the studio's Go check holds the app from: every Go line changed after it must be clean.
# Empty until the repository's first commit, then that commit's hash.
GO_BASELINE :=

# This machine's own settings, in a file git ignores. On the maintainer's machine it sets STUDIO_TOOLS,
# the folder of the studio's checks, which are not part of this repository.
-include local.mk

# The version a build carries; a release sets it from its tag.
VERSION ?= dev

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

# Run the program.
.PHONY: run
run:
	go run ./cmd/linkwy

# Run the program under Air, rebuilt on every change.
.PHONY: watch
watch:
	air

# Compile the CSS: styles/app.css into static/css/app.css.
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

# Run the tests; a failing test fails the command.
.PHONY: test
test:
	go test -count=1 ./...

# Run the studio's checks, where this machine has them — the briefing, the Go code, the scripts and
# the layout of the whole repository, from its root — then the tests.
.PHONY: check
check:
ifdef STUDIO_TOOLS
	@python3 $(STUDIO_TOOLS)/claude_md_check.py CLAUDE.md
	@python3 $(STUDIO_TOOLS)/go_check.py --root . --since "$(GO_BASELINE)"
	@python3 $(STUDIO_TOOLS)/js_check.py --root .
	@python3 $(STUDIO_TOOLS)/repo_check.py --root ..
else
	@echo "make check: the studio's checks are not on this machine; the tests run alone"
endif
	@$(MAKE) --no-print-directory test

# Build the program into build/, which git ignores.
.PHONY: build
build:
	go build -trimpath -ldflags "-X main.version=$(VERSION)" -o build/linkwy ./cmd/linkwy

# The commands whose subject is not written yet. Each says what it waits for and fails, so none passes by doing nothing.
NOT_YET_editor := the notes editor's bundle
NOT_YET_ent-gen := the data model's schema
NOT_YET_migrate := the data model's schema
NOT_YET_desktop := the desktop window
NOT_YET_image := the server image
.PHONY: editor ent-gen migrate desktop image
editor ent-gen migrate desktop image:
	@echo "make $@: not built yet — it waits for $(NOT_YET_$@)" >&2; exit 1
