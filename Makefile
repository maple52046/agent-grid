VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
GOFLAGS_BUILD := -trimpath -ldflags "$(LDFLAGS)"
DIST := dist

CLIENT_PLATFORMS := linux/amd64 linux/arm64 windows/amd64 darwin/amd64 darwin/arm64
SERVER_PLATFORMS := linux/amd64 linux/arm64

GOLANGCI_LINT ?= $(shell command -v golangci-lint 2>/dev/null || echo $(HOME)/go/bin/golangci-lint)

.PHONY: all check fmt-check vet lint test test-race build cross-build dashboard dashboard-check dashboard-e2e clean

all: check build

check: fmt-check vet lint test-race

# gofmt walks every directory, so node_modules (which can ship Go files) is skipped here;
# the go commands skip it through the ignore directive in go.mod.
fmt-check:
	@out=$$(find . -name '*.go' -not -path '*/node_modules/*' -exec gofmt -l {} +); \
	if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

vet:
	go vet ./...

lint:
	$(GOLANGCI_LINT) run ./...

test:
	go test ./...

test-race:
	go test -race ./...

dashboard:
	cd dashboard && npm ci && npm run build

dashboard-check:
	cd dashboard && npx tsc -b && npm run lint && npm run format:check && npm test

# Playwright against the real server with the dashboard embedded; needs
# `npx playwright install chromium` once.
dashboard-e2e: build
	cd dashboard && npm run e2e

build:
	CGO_ENABLED=0 go build $(GOFLAGS_BUILD) -o $(DIST)/agentgrid-server ./cmd/agentgrid-server
	CGO_ENABLED=0 go build $(GOFLAGS_BUILD) -o $(DIST)/agentgrid ./cmd/agentgrid

cross-build:
	@mkdir -p $(DIST)/release
	@for p in $(SERVER_PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		echo "agentgrid-server $$os/$$arch"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build $(GOFLAGS_BUILD) \
			-o $(DIST)/release/agentgrid-server_$${os}_$${arch} ./cmd/agentgrid-server || exit 1; \
	done
	@for p in $(CLIENT_PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; ext=""; [ "$$os" = windows ] && ext=.exe; \
		echo "agentgrid $$os/$$arch"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build $(GOFLAGS_BUILD) \
			-o $(DIST)/release/agentgrid_$${os}_$${arch}$$ext ./cmd/agentgrid || exit 1; \
	done
	@cd $(DIST)/release && sha256sum agentgrid* > SHA256SUMS

clean:
	rm -rf $(DIST)
