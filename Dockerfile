# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27.4
ARG BUN_VERSION=1.4.5

FROM --platform=$BUILDPLATFORM oven/bun:${BUN_VERSION} AS miniapp
WORKDIR /src/miniapp
COPY miniapp/package.json miniapp/bun.lock miniapp/bunfig.toml ./
RUN bun install --frozen-lockfile
COPY miniapp/ ./
RUN bun run build

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION} AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
COPY --from=miniapp /src/miniapp/dist ./miniapp/dist
ARG TARGETOS TARGETARCH VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -buildvcs=false -ldflags="-s -w -X main.version=${VERSION}" -o /out/cloubot ./cmd/cloubot
# The embedded NATS broker needs a writable temp dir for its JetStream store.
RUN mkdir /out/tmp

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build --chown=65534:65534 /out/tmp /tmp
COPY --from=build /out/cloubot /cloubot
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/cloubot"]
