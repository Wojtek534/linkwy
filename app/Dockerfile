# Dockerfile — the server image: Linkwy built from this folder, on a base that holds the program and no shell.
# Written by: hand.
# Read by: make image; the pipeline (.github/workflows/check.yml); the updater, which proposes each base's next digest.

# Each base is held to the digest of its tag, so the same commit always builds on the same two images.
# The first is Go at the release go.mod's toolchain line names: the two move together.
FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine3.24@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

# The toolchain is the image's own: a go.mod that asks for a newer one fails the build, and none is fetched.
ENV GOTOOLCHAIN=local CGO_ENABLED=0 GOFLAGS=-buildvcs=false

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .

# The program is built by the builder's own processor for the image's, so no emulator runs. The empty folder
# becomes /data below, owned by the user the program runs as.
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags "-s -w -X 'main.version=${VERSION}'" -o /out/linkwy ./cmd/linkwy \
    && mkdir /out/data

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

ARG REVISION
LABEL org.opencontainers.image.revision=$REVISION

COPY --from=build /out/linkwy /linkwy
COPY --from=build --chown=65532:65532 /out/data /data

# The server edition, with everything it keeps in /data. Every other setting is an LW_ variable at run time.
ENV LW_EDITION=server LW_DATA_DIR=/data

# The base's unprivileged user, by number, so the engine can tell it is not root without reading the image.
USER 65532:65532
VOLUME /data
EXPOSE 8080

# The program asks itself: the image holds no other program to ask with.
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --start-interval=2s --retries=3 CMD ["/linkwy", "health"]

ENTRYPOINT ["/linkwy"]
CMD ["serve"]
