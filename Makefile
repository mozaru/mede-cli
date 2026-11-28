VERSION ?= 2.0.0
BUILD_TIME := $(shell date -u +"%Y.%m%d.%H%M" 2>/dev/null || echo "local")
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)

.PHONY: format lint test coverage build matrix clean

format:
	gofmt -s -w cmd internal locales

lint:
	go vet ./cmd/... ./internal/... ./locales/...

test:
	CGO_ENABLED=0 go test -race ./cmd/... ./internal/... ./locales/...

coverage:
	CGO_ENABLED=0 go test -coverprofile=coverage.out ./cmd/... ./internal/... ./locales/...
	go tool cover -func=coverage.out

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/mede-cli ./cmd/mede-cli

matrix:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/mede-cli-$(VERSION)-windows-amd64.exe ./cmd/mede-cli
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/mede-cli-$(VERSION)-windows-arm64.exe ./cmd/mede-cli
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/mede-cli-$(VERSION)-linux-amd64 ./cmd/mede-cli
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/mede-cli-$(VERSION)-linux-arm64 ./cmd/mede-cli
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/mede-cli-$(VERSION)-darwin-amd64 ./cmd/mede-cli
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/mede-cli-$(VERSION)-darwin-arm64 ./cmd/mede-cli

clean:
	rm -rf bin dist coverage.out
