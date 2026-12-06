# tools/legacy/Makefile — build the exporter and run its checks.
# Written by: hand.
# Read by: make, locally and in CI.

-include local.mk
.PHONY: build check test

build:
	mkdir -p build
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o build/legacy-export-linux-amd64 .
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o build/legacy-export-linux-arm64 .

test:
	go test -count=1 ./...

check:
	go vet ./...
	$(MAKE) test
ifneq ($(strip $(STUDIO_TOOLS)),)
	python3 "$(STUDIO_TOOLS)/go_check.py" --root .
endif
