# k8sec build
#   make            build ./bin/k8sec for this machine
#   make dist       macOS + Linux binaries (amd64 & arm64) and .tar.gz archives in dist/
#   make release    tag the next patch version and push (CI builds, releases and updates the Homebrew tap)

PROJECT      := k8sec
VERSION      ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
NEXT_VERSION := $(shell git describe --tags --abbrev=0 | awk -F . '{OFS="."; $$NF+=1; print}')
NOW          := $(shell date -u +'%Y%m%d-%H%M%S')
LDFLAGS      := -s -w -X main.VERSION=$(VERSION) -X main.BUILDTIME=$(NOW)
PLATFORMS    := darwin/arm64 darwin/amd64 linux/amd64 linux/arm64
DIST         := dist

.PHONY: all build test vet install dist checksums formula release fmt commit clean clean-dist install_for_ackers help

all: build

build: ## build ./bin/k8sec for this machine
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(PROJECT) .

test: ## run all tests
	go test ./...

vet: ## go vet + gofmt check
	go vet ./...
	@test -z "$$(gofmt -l .)" || { echo "gofmt needed:"; gofmt -l .; exit 1; }

install: ## install into $GOPATH/bin
	go install -trimpath -ldflags "$(LDFLAGS)" .

install_for_ackers: build
	cp bin/$(PROJECT) ~/.shell/$(PROJECT)

dist: clean-dist ## cross-compile macOS + Linux into dist/
	@mkdir -p $(DIST)
	@set -e; for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		name=$(PROJECT)-$(VERSION)-$$os-$$arch; \
		echo "building $$name"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch \
			go build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST)/$$name/$(PROJECT) .; \
		cp README.md LICENCE $(DIST)/$$name/; \
		tar -C $(DIST) -czf $(DIST)/$$name.tar.gz $$name; \
	done
	@$(MAKE) --no-print-directory checksums
	@ls -1 $(DIST)

checksums:
	@cd $(DIST) && shasum -a 256 *.tar.gz > SHA256SUMS

formula: ## print the Homebrew formula for the current dist/ build
	@scripts/homebrew-formula.sh $(VERSION) $(DIST)/SHA256SUMS

release: fmt ## tag the next patch version and push it
	@git tag -a $(NEXT_VERSION) -m "Release $(NEXT_VERSION)"
	@git push --all
	@git push --tags

fmt:
	@go mod tidy
	@goimports -w .
	@gofmt -w -s .
	@go clean ./...

commit: fmt
	@govulncheck ./...
	@git add .
	@git commit -a -m "$(filter-out $@,$(MAKECMDGOALS))"
	@git pull
	@git push

clean-dist:
	rm -rf $(DIST)

clean: clean-dist ## remove build output
	rm -rf bin

help:
	@grep -E '^[a-z_-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

%:
	@:
