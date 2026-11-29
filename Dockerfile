# syntax=docker/dockerfile:1
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Multi-stage build producing a single static binary (frontend embedded) on a
# distroless, non-root base image.

ARG NODE_VERSION=24
ARG GO_VERSION=1.26

FROM node:${NODE_VERSION}-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

FROM golang:${GO_VERSION}-alpine AS backend
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /src/frontend/build ./internal/web/dist
ARG VERSION=dev
ARG COMMIT=unknown
ARG DATE=unknown
ARG MODULE=github.com/projector22/symmetrical-spoon/backend
RUN CGO_ENABLED=0 go build -trimpath \
	-ldflags "-s -w -X ${MODULE}/internal/version.Version=${VERSION} -X ${MODULE}/internal/version.Commit=${COMMIT} -X ${MODULE}/internal/version.Date=${DATE}" \
	-o /out/mastermind ./cmd/server \
	&& mkdir -p /out/data

FROM gcr.io/distroless/static:nonroot
LABEL org.opencontainers.image.title="Mastermind" \
	org.opencontainers.image.description="Self-hosted Mastermind code-breaking game" \
	org.opencontainers.image.source="https://github.com/projector22/symmetrical-spoon" \
	org.opencontainers.image.licenses="GPL-3.0-or-later"
COPY --from=backend /out/mastermind /mastermind
COPY --from=backend --chown=65532:65532 /out/data /data
ENV PORT=8080 \
	DB_PATH=/data/mastermind.db
EXPOSE 8080
VOLUME ["/data"]
USER 65532:65532
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
	CMD ["/mastermind", "--healthcheck"]
ENTRYPOINT ["/mastermind"]
