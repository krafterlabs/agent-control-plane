GO ?= go
TEST_PKGS = $(shell $(GO) list ./...)
BIN := bin/acp

.PHONY: release-cut build web-test test test-pkgs fmt vet setup rollback generate check-generated bench bench-baseline bench-compare dist test-scripts lint ci hooks cover verify ship web web-check

build: web
	@mkdir -p bin
	$(GO) build -o $(BIN) ./cmd/acp

fmt:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

vet:
	$(GO) vet ./...

lint: fmt vet
	GOOS=darwin GOARCH=amd64 $(GO) vet ./...
	GOOS=darwin GOARCH=arm64 $(GO) vet ./...

test: web fmt vet check-generated
	$(GO) test -race -count=1 $(TEST_PKGS)

test-pkgs:
	@echo $(TEST_PKGS)

GENERATED := internal/app/wire_gen.go internal/terminal/terminalmock/host.go

generate:
	$(GO) tool wire gen ./internal/app
	$(GO) generate ./internal/terminal

check-generated:
	@set -e; tmp="$$(mktemp -d)"; trap 'rm -rf "$$tmp"' EXIT; \
	for f in $(GENERATED); do mkdir -p "$$tmp/$$(dirname $$f)"; cp $$f "$$tmp/$$f"; done; \
	$(MAKE) -s generate >/dev/null; \
	for f in $(GENERATED); do cmp -s $$f "$$tmp/$$f" || { echo "stale generated file: $$f (run make generate)"; exit 1; }; done

setup: web
	@mkdir -p bin
	$(if $(DRY_RUN),GOPROXY=off GOFLAGS=-mod=mod) $(GO) build -o $(BIN) ./cmd/acp
	$(BIN) setup -g $(if $(DRY_RUN),--plan,--apply)

rollback: build
	$(BIN) setup -g --rollback $(if $(DRY_RUN),--dry-run,) $(if $(GENERATION),--generation $(GENERATION),)

bench:
	@mkdir -p bin/bench
	$(GO) test -run '^$$' -bench . -benchmem -count=6 ./internal/... | tee bin/bench/new.txt

bench-baseline:
	cp bin/bench/new.txt bin/bench/baseline.txt

bench-compare:
	$(GO) tool benchstat bin/bench/baseline.txt bin/bench/new.txt

dist:
	goreleaser build --snapshot --clean

hooks:
	git config core.hooksPath .githooks
	@echo "git hooks enabled: .githooks/pre-commit and pre-push"

cover: web
	@mkdir -p bin
	$(GO) test -count=1 -covermode=atomic -coverprofile=bin/cover.out ./...
	sh scripts/cover-check.sh bin/cover.out

release-cut:
	sh scripts/release-cut.sh CHANGELOG.md "$$(date -u +%F)"

test-scripts:
	sh scripts/no-python.sh
	sh scripts/test-install.sh
	sh scripts/test-uninstall.sh
	sh scripts/test-hooks.sh
	sh scripts/test-verify.sh
	sh scripts/test-ci.sh
	sh scripts/test-cover-check.sh
	sh scripts/test-release-version.sh
	sh scripts/test-release-notes.sh
	sh scripts/test-truncation.sh
	sh scripts/test-publish-tap.sh
	sh scripts/test-graphify-hook.sh
	@if command -v shellcheck >/dev/null 2>&1; then shellcheck -s sh install.sh uninstall.sh scripts/*.sh .claude/hooks/*.sh; else echo "shellcheck not installed; skipped"; fi

verify:
	sh scripts/verify.sh

ci: verify

WEB_SOURCES := $(shell find web/src web/scripts web/public -type f 2>/dev/null) web/index.html web/package.json web/vite.config.ts web/tsconfig.json

web: web/dist/index.html

web/node_modules: web/package-lock.json
	npm --prefix web ci
	@touch web/node_modules

web/dist/index.html: web/node_modules $(WEB_SOURCES)
	npm --prefix web run build

web-test: web/node_modules
	npm --prefix web run typecheck
	npm --prefix web test

ship:
	@b=$$(git rev-parse --abbrev-ref HEAD); \
	[ "$$b" != master ] || { echo "ship: refusing to push master; use a branch and a pull request"; exit 1; }; \
	[ -z "$$(git status --porcelain)" ] || { echo "ship: working tree is dirty; commit or stash first"; exit 1; }
	$(MAKE) verify
	git push -u origin "$$(git rev-parse --abbrev-ref HEAD)"
