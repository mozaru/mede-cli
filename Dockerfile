# Stage 1: Build Astro Static Website
FROM node:24-alpine AS website-builder
WORKDIR /web
COPY website/package*.json ./
RUN npm ci
COPY website/ ./
RUN npm run build

# Stage 2: Build Go CLI Matrix & Web Server
FROM golang:1.26-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY locales/ ./locales/

ARG VERSION=2.1.0
ARG BUILD_TIME=docker
ENV CGO_ENABLED=0
RUN go build -ldflags "-s -w" -o /out/mede-web ./cmd/mede-web && \
    mkdir -p /out/downloads && \
    GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}" -o /out/downloads/mede-cli-${VERSION}-windows-amd64.exe ./cmd/mede-cli && \
    GOOS=windows GOARCH=arm64 go build -ldflags "-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}" -o /out/downloads/mede-cli-${VERSION}-windows-arm64.exe ./cmd/mede-cli && \
    GOOS=linux   GOARCH=amd64 go build -ldflags "-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}" -o /out/downloads/mede-cli-${VERSION}-linux-amd64 ./cmd/mede-cli && \
    GOOS=linux   GOARCH=arm64 go build -ldflags "-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}" -o /out/downloads/mede-cli-${VERSION}-linux-arm64 ./cmd/mede-cli && \
    GOOS=darwin  GOARCH=amd64 go build -ldflags "-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}" -o /out/downloads/mede-cli-${VERSION}-darwin-amd64 ./cmd/mede-cli && \
    GOOS=darwin  GOARCH=arm64 go build -ldflags "-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}" -o /out/downloads/mede-cli-${VERSION}-darwin-arm64 ./cmd/mede-cli && \
    cd /out/downloads && sha256sum mede-cli-* > SHA256SUMS

# Stage 3: Minimal Runtime Image
FROM alpine:3.21
RUN adduser -D -u 1654 app
WORKDIR /app
COPY --from=go-builder /out/mede-web ./mede-web
COPY --from=website-builder /web/dist ./wwwroot
COPY --from=go-builder /out/downloads ./wwwroot/downloads
RUN mkdir -p /app/data && chown -R app:app /app

USER app
ENV PORT=8080
ENV STATIC_DIR=/app/wwwroot
ENV DATA_DIR=/app/data
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --retries=3 CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["./mede-web"]
