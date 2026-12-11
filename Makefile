BINARY  := plumbline
BIN_DIR := bin
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

# Paths passed to `make run`, e.g. make run ARGS="--format github testdata"
ARGS ?= testdata/sample-contract

.PHONY: help build test lint template-check fuzz vulncheck cover run corpus corpus-check corpus-classify clean

help: ## Show this help
	@grep -hE '^[a-z-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-8s\033[0m %s\n", $$1, $$2}'

build: ## Build the plumbline binary into bin/
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY) ./cmd/plumbline

test: ## Run the test suite with the race detector
	go test -race ./...

# gofmt is pointed at the repository's own tracked Go files rather than at `.`.
# A local Go toolchain unpacked into the working tree — .toolchain/ is
# gitignored, and 269MB of it — is still walked by `gofmt -l .`, which buries
# the repository's own files under thousands of lines about the toolchain's own
# test data. That makes the target useless exactly when somebody is pinning
# their Go version to match go.mod.
lint: template-check ## Check formatting, vet, and run golangci-lint
	@unformatted=$$(git ls-files '*.go' | xargs gofmt -l); \
	if [ -n "$$unformatted" ]; then \
		echo "gofmt needs to run on:"; echo "$$unformatted"; exit 1; \
	fi
	go vet ./...
	golangci-lint run

# rules/_template is the starting point a contributor copies. Its directory
# name begins with an underscore, which means `./...` does not match it: `go
# build ./...`, `go vet ./...` and `golangci-lint run` all skip it in silence.
# A broken template would therefore pass every check here and fail only for
# the person who copied it. Naming the directory explicitly does compile it.
template-check: ## Compile and vet the rule template, which ./... silently skips
	go build -o /dev/null ./rules/_template
	go vet ./rules/_template
	@echo "template-check: rules/_template compiles"

# FUZZTIME is overridable: `make fuzz FUZZTIME=5m`. The seed corpus already
# runs as part of `make test`, because `go test` executes a fuzz target's
# seeds; this target is the part that explores new inputs. A crasher is written
# to internal/syntax/testdata/fuzz/ and makes the failure reproducible with a
# plain `go test` afterwards, so commit it with the fix.
FUZZTIME ?= 60s

fuzz: ## Fuzz the parser facade (override with FUZZTIME=5m)
	go test ./internal/syntax/ -run FuzzParse -fuzz FuzzParse -fuzztime $(FUZZTIME)

# Pinned to the same version the Deep checks workflow uses, so a local answer
# and a CI answer cannot differ by scanner version. Note what a green result
# means: nothing Plumbline CALLS is affected. It is not a statement about the
# standard library the binary is built against.
vulncheck: ## Scan for known vulnerabilities in code Plumbline calls
	go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...

cover: ## Report test coverage per function
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

run: build ## Lint the sample contract (override with ARGS=...)
	./$(BIN_DIR)/$(BINARY) $(ARGS)

corpus: build ## Lint the pinned third-party corpus and report per-rule counts
	@./corpus/run.sh

corpus-check: build ## Lint the corpus and fail if the counts left the baseline
	@./corpus/run.sh --check

corpus-classify: ## Reconcile the hand classification and print the published tables
	@./corpus/classify.sh --check

clean: ## Remove build output
	rm -rf $(BIN_DIR) coverage.out
