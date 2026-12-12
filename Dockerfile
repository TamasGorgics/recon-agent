# syntax=docker/dockerfile:1
#
# Local demo image for M5-12. One image carries the five runtime binaries so the
# compose services (api, worker, outbox) and the one-shot demo-setup all run the
# exact same build. This image is for `recon-agent:local` only: no source tree,
# no Chrome/PDF runtime, no secrets. The first build needs network access for the
# base images and Go modules; repeat runs are offline once the image exists.
FROM golang:1.27.3-alpine AS builder

WORKDIR /src

ENV CGO_ENABLED=0 \
    GOOS=linux

# git is only needed when a module proxy falls back to a VCS fetch; ca-certificates
# keeps that path working if a dependency is resolved over HTTPS.
RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -trimpath -ldflags="-s -w" -o /out/recon ./cmd/recon \
    && go build -trimpath -ldflags="-s -w" -o /out/recon-api ./cmd/api \
    && go build -trimpath -ldflags="-s -w" -o /out/recon-worker ./cmd/worker \
    && go build -trimpath -ldflags="-s -w" -o /out/recon-outbox ./cmd/outbox \
    && go build -trimpath -ldflags="-s -w" -o /out/recon-eval ./cmd/recon-eval

FROM alpine:3.22

# wget is used by the compose healthchecks; postgresql-client provides psql for
# the demo setup assertions; tzdata pins UTC day boundaries.
RUN apk add --no-cache ca-certificates wget postgresql-client tzdata

COPY --from=builder /out/recon /usr/local/bin/recon
COPY --from=builder /out/recon-api /usr/local/bin/recon-api
COPY --from=builder /out/recon-worker /usr/local/bin/recon-worker
COPY --from=builder /out/recon-outbox /usr/local/bin/recon-outbox
COPY --from=builder /out/recon-eval /usr/local/bin/recon-eval

WORKDIR /app

# Runtime assets only. The binaries embed migrations, prompts, the pricing
# registry, templates, and static UI assets; the files below are read from disk
# by the CLI/eval runner or by the API/worker policy loader.
COPY policy.yaml models.yaml ./
# Prompt assets only; the Go embed source stays in the builder stage.
COPY prompts/README.md prompts/README.md
COPY prompts/v1/ prompts/v1/
COPY prompts/v2/ prompts/v2/
COPY eval/cassettes/ eval/cassettes/
COPY eval/datasets/ eval/datasets/
COPY eval/thresholds.yaml eval/thresholds.yaml
COPY scripts/ scripts/

ENV TZ=UTC

# The image runs as root intentionally: the demo bind-mounts ./artifacts/demo
# for the HTML report, and an unprivileged UID would make the host directory
# unwritable on a default macOS/Linux checkout. This is a local-only image.
CMD ["recon", "--help"]
