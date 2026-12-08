APP_NAME := sylos
UI_DIR := ui
UI_DIST := internal/ui/dist
BIN := bin/$(APP_NAME)
DIST_DIR := dist
OAUTH_ENV := oauth.env
OAUTH_KEY := oauth.key
PARENT := $(abspath ..)
# Release zip version (no leading v). Override: make release VERSION=0.8.0
# Prefer an exact git tag when present (v0.8.0 → 0.8.0).
VERSION ?= $(shell git describe --tags --exact-match 2>/dev/null | sed 's/^v//' || echo dev)

# Reveal enc: values from oauth.env using oauth.key for -ldflags bake.
OAUTH_CMD := go run ../Sylos-API/cmd/oauthenv
OAUTH_LDFLAGS := $(shell $(OAUTH_CMD) ldflags $(OAUTH_ENV) $(OAUTH_KEY) 2>/dev/null)

# Repos to test before build/release. Paths are relative to this Makefile's parent.
TEST_REPOS := Sylos Sylos-API Migration-Engine Sylos-FS Spectra Go-Path-Linter

.PHONY: build run ui ui/dist ensure-ui-dist release release-binaries tidy fmt test test-all clean oauth-genkey oauth-encrypt

# SKIP_TESTS=1 skips test-all so you can link a binary from a tree that fails
# unit tests and point it at other scenarios. Example: make build SKIP_TESTS=1
# release always runs test-all regardless of SKIP_TESTS.
BUILD_DEPS := ensure-ui-dist ui/dist
ifneq ($(SKIP_TESTS),1)
BUILD_DEPS := ensure-ui-dist test-all ui/dist
endif

# Fresh clone: seed embed dist if missing, test siblings (unless SKIP_TESTS=1), rebuild UI, then link.
build: $(BUILD_DEPS)
	@if [ "$(SKIP_TESTS)" = "1" ]; then echo "=== SKIP_TESTS=1: building without test-all ==="; fi
	go build -ldflags "$(OAUTH_LDFLAGS)" -o $(BIN) ./cmd/sylos

run: build
	./$(BIN)

ui: ui/dist

# //go:embed needs at least one file under internal/ui/dist before go test/build.
ensure-ui-dist:
	@if [ ! -f "$(UI_DIST)/index.html" ]; then \
		echo "=== Seeding $(UI_DIST) for go:embed (first build) ==="; \
		$(MAKE) ui/dist; \
	fi

ui/dist:
	@if [ -d "$(UI_DIR)" ]; then \
		(cd $(UI_DIR) && npm ci --legacy-peer-deps && VITE_API_BASE= npm run build); \
		rm -rf $(UI_DIST); \
		mkdir -p $(UI_DIST); \
		cp -r $(UI_DIR)/dist/. $(UI_DIST)/; \
	elif [ -f "$(UI_DIST)/index.html" ]; then \
		echo "using existing $(UI_DIST)"; \
	else \
		echo "missing $(UI_DIR) (symlink to ../Sylos-UI) and $(UI_DIST); clone Sylos-UI as a sibling and: ln -sfn ../Sylos-UI ui"; \
		exit 1; \
	fi

# Always gate release on test-all (do not honor SKIP_TESTS).
release: ensure-ui-dist test-all ui/dist release-binaries

# Cross-compile CGO-free Linux/Windows amd64 zips into dist/. Requires ui/dist.
release-binaries:
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "$(OAUTH_LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)-linux-amd64 ./cmd/sylos
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags "$(OAUTH_LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)-windows-amd64.exe ./cmd/sylos
	cd $(DIST_DIR) && zip -q -j $(APP_NAME)-$(VERSION)-linux-amd64.zip $(APP_NAME)-linux-amd64
	cd $(DIST_DIR) && zip -q -j $(APP_NAME)-$(VERSION)-windows-amd64.zip $(APP_NAME)-windows-amd64.exe
	@echo "wrote $(DIST_DIR)/$(APP_NAME)-$(VERSION)-linux-amd64.zip"
	@echo "wrote $(DIST_DIR)/$(APP_NAME)-$(VERSION)-windows-amd64.zip"

# Create oauth.key (32-byte hex). Intended to be committed with oauth.env.
oauth-genkey:
	$(OAUTH_CMD) genkey $(OAUTH_KEY)

# Rewrite plaintext values in oauth.env as enc:… (skips already-encrypted lines).
oauth-encrypt:
	$(OAUTH_CMD) encrypt $(OAUTH_ENV) $(OAUTH_KEY)

tidy:
	go mod tidy

fmt:
	go fmt ./...

test:
	go test ./...

# Run go test in this repo and each replace sibling that exists. Continues after
# failures so the log shows every broken suite, then exits non-zero with a summary.
test-all:
	@failed=""; \
	for name in $(TEST_REPOS); do \
		if [ "$$name" = "Sylos" ]; then \
			dir="$(CURDIR)"; \
		else \
			dir="$(PARENT)/$$name"; \
		fi; \
		if [ ! -d "$$dir" ]; then \
			echo "=== Skipping $$name (missing $$dir) ==="; \
			continue; \
		fi; \
		if [ ! -f "$$dir/go.mod" ]; then \
			echo "=== Skipping $$name (no go.mod in $$dir) ==="; \
			continue; \
		fi; \
		echo "=== Testing $$name ==="; \
		if ! (cd "$$dir" && go test ./... -count=1); then \
			echo "=== FAILED $$name ==="; \
			failed="$$failed $$name"; \
		else \
			echo "=== OK $$name ==="; \
		fi; \
	done; \
	if [ -n "$$failed" ]; then \
		echo ""; \
		echo "test-all failed for:$$failed"; \
		echo "See FAIL output and stack traces above."; \
		exit 1; \
	fi; \
	echo ""; \
	echo "test-all: all repos passed."

clean:
	rm -rf $(BIN) $(UI_DIST) $(DIST_DIR)
