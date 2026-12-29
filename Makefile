# Pinbox development tasks. Run `make help` for the list.

GO ?= go
DIST ?= dist
PKG := ./cmd/pinbox

.PHONY: help hooks test vet cross-build check-changeset

help:
	@echo "Pinbox make targets:"
	@echo "  make hooks           Install local git hooks (core.hooksPath=.githooks)"
	@echo "  make test            Run Go tests"
	@echo "  make vet             Run go vet"
	@echo "  make cross-build     Cross-compile linux/amd64, darwin/arm64, windows/amd64 (CGO_ENABLED=0)"
	@echo "  make check-changeset Check that this branch adds a changeset vs origin/main"

hooks:
	git config core.hooksPath .githooks
	@echo "Git hooks installed. Commits now require Conventional Commits, e.g.:"
	@echo "  chore: init repo infra"

test:
	$(GO) test -count=1 ./...

vet:
	$(GO) vet ./...

cross-build:
	mkdir -p $(DIST)
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 $(GO) build -o $(DIST)/pinbox-linux-amd64 $(PKG)
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 $(GO) build -o $(DIST)/pinbox-darwin-arm64 $(PKG)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -o $(DIST)/pinbox-windows-amd64.exe $(PKG)
	@echo "Cross-build OK:"
	@ls -l $(DIST)/pinbox-linux-amd64 $(DIST)/pinbox-darwin-arm64 $(DIST)/pinbox-windows-amd64.exe

check-changeset:
	BASE_REF=origin/main PR_TITLE="$${PR_TITLE:-}" HEAD_REF="$${HEAD_REF:-}" ./scripts/check-changeset.sh
