# The commands to build, check and test rivus. `make` or `make help` lists them.
#
#   make setup   on a new machine: Go, the Dart SDK and `dart pub get` (once; not Rust)
#   make check   before a push (about a minute): build, gofmt, go vet and the short tests (TestDogfood skips itself unless RIVUS_DOGFOOD=1: rivus analysing itself runs only in a CI run by hand)
#   make test    every test, with the Dart and Rust extractors (what CI runs on main); a few minutes
#
# CI runs the same tests (a pull request with -short, main without): .github/workflows/ci.yml.

.DEFAULT_GOAL := help
.PHONY: help setup build check test shard-check test-shard go-warm zoo-dart-gen bench-go bench-dart bench bench-flow

# the extractors that `make test` needs (a language whose extractor is not there FAILS, it is not skipped)
RIVUS_DART ?= dart
RIVUS_RUST ?= $(CURDIR)/extractor/rust/target/debug/rivus-rust

help: ## list the commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | sed -E 's/^([a-z-]+):.*## (.*)/  make \1\t\2/' | expand -t 24

setup: ## install Go and Dart if they are missing, and run dart pub get (Linux; not Rust). Run `make check` after it
	bash scripts/dev-setup.sh

build: ## build rivus (./rivus) with the hashes of the source of the extractors built in (a plain `go build` leaves them "unknown"), and every package
	go build -ldflags "-X main.rustSourceHash=$$(go run ./scripts/extractor-hash rust) -X main.dartSourceHash=$$(go run ./scripts/extractor-hash dart)" -o rivus ./cmd/rivus
	go build ./...

# how many test packages, and how many parallel tests in a package, `make check` runs at once (not all the cores: several sessions run it on one
# machine; five at once took the load to 60 on 12 cores). `make check CHECK_P=12` for the speed.
CHECK_P ?= 3

check: ## before a push (about a minute): build, gofmt, go vet, the short tests (TestDogfood is skipped without RIVUS_DOGFOOD=1; CHECK_P=<n> packages and tests at once, 3 by default)
	go build ./...
	@bad="$$(gofmt -l cmd internal)"; if [ -n "$$bad" ]; then echo "gofmt: not formatted:"; echo "$$bad"; exit 1; fi
	go vet ./...
	go test -short -count=1 -p $(CHECK_P) -parallel $(CHECK_P) ./...

test: ## every test, with the Dart and Rust extractors (what CI runs on main)
	@command -v "$(firstword $(RIVUS_DART))" >/dev/null || { echo "make test: no dart ($(RIVUS_DART))"; exit 1; }
	@[ -x "$(RIVUS_RUST)" ] || { echo "make test: no Rust extractor at $(RIVUS_RUST) (in extractor/rust: RIVUS_EXTRACTOR_SRC_HASH=$$(go run ./scripts/extractor-hash rust) cargo build)"; exit 1; }
	go vet ./...
	RIVUS_DART="$(RIVUS_DART)" RIVUS_RUST="$(RIVUS_RUST)" RIVUS_REQUIRE_DART=1 RIVUS_REQUIRE_RUST=1 go test -count=1 -timeout 40m ./...

shard-check: ## check that the shards of the tests of cmd/rivus (scripts/shard.sh) run every test exactly once (N=<number of shards>, 4 as in CI)
	@set -e; n=$(or $(N),4); \
	list=$$(go test -list '.' ./cmd/rivus | grep -E '^(Test|Example)' | LC_ALL=C sort); \
	got=$$(for i in $$(seq 0 $$((n - 1))); do c=$$(ALL="$$list" bash scripts/shard.sh $$i $$n); \
	  [ -n "$$c" ] || { echo "shard $$i has no test" >&2; exit 1; }; echo "shard $$i/$$n: $$(echo "$$c" | wc -l | tr -d ' ') tests" >&2; echo "$$c"; done); \
	dup=$$(echo "$$got" | LC_ALL=C sort | uniq -d); [ -z "$$dup" ] || { echo "run more than once:"; echo "$$dup"; exit 1; }; \
	[ "$$(echo "$$got" | LC_ALL=C sort)" = "$$list" ] || { echo "the union of the shards is not the list of the tests"; exit 1; }; \
	echo "ok: $$(echo "$$list" | wc -l | tr -d ' ') tests, each in exactly one of $$n shards"

test-shard: ## run one shard of the tests of cmd/rivus, as CI does: I=<index> N=<number of shards> (SHORT=-short, RIVUS_DART, RIVUS_RUST, RIVUS_REQUIRE_* from the environment)
	@set -e; [ -n "$(I)" ] && [ -n "$(N)" ] || { echo "usage: make test-shard I=0 N=4"; exit 1; }; \
	names=$$(bash scripts/shard.sh "$(I)" "$(N)"); \
	[ -n "$$names" ] || { echo "shard $(I)/$(N) has no test" >&2; exit 1; }; \
	echo "shard $(I)/$(N): $$(echo "$$names" | wc -l | tr -d ' ') tests"; \
	regex="^($$(echo "$$names" | paste -sd'|' -))\$$"; \
	go test $${SHORT:+"$$SHORT"} -timeout 30m -run "$$regex" ./cmd/rivus

bench-go: build ## the table of how the flows of rivus agree with the ground truth of rivus-bench for Go, per kind of syntax (Markdown): BENCH=<checkout of rivus-bench> (or RIVUS_BENCH)
	@bench="$(or $(BENCH),$(RIVUS_BENCH))"; [ -n "$$bench" ] || { echo "make bench-go: BENCH=<checkout of rivus-bench> (or RIVUS_BENCH) is not set"; exit 1; }; \
	go run ./scripts/benchcmp -bench "$$bench" -rivus "$(CURDIR)/rivus" -lang go

bench-dart: build ## the same table for Dart (needs the Dart SDK, the Dart extractor of rivus and `dart pub get --offline` of fixtures/dart; without them it says Dart was not run and stops): BENCH=<checkout of rivus-bench> (or RIVUS_BENCH), RIVUS_DART_EXTRACTOR
	@bench="$(or $(BENCH),$(RIVUS_BENCH))"; [ -n "$$bench" ] || { echo "make bench-dart: BENCH=<checkout of rivus-bench> (or RIVUS_BENCH) is not set"; exit 1; }; \
	go run ./scripts/benchcmp -bench "$$bench" -rivus "$(CURDIR)/rivus" -lang dart

bench: build ## the tables of Go and Dart, a table for each language (Markdown): BENCH=<checkout of rivus-bench> (or RIVUS_BENCH)
	@bench="$(or $(BENCH),$(RIVUS_BENCH))"; [ -n "$$bench" ] || { echo "make bench: BENCH=<checkout of rivus-bench> (or RIVUS_BENCH) is not set"; exit 1; }; \
	go run ./scripts/benchcmp -bench "$$bench" -rivus "$(CURDIR)/rivus" -lang go,dart

bench-flow: build ## the rows (rows.tsv) and the counts (summary.md) of the flow of values in BENCH_OUT (bench-out), with rivus-bench at the commit of scripts/bench/rivus-bench.version (RIVUS_BENCH=<checkout> to use yours; BENCH_LANGS=go,dart)
	bash scripts/bench/flow.sh "$(or $(BENCH_OUT),bench-out)"

go-warm: ## compile the dependencies of every module of testdata into the build cache (the tests read them with `go list -export`: 14 s on a cold cache, 3 s on a warm one)
	@set -e; for gm in $$(find testdata/zoo-go testdata/zoo-go-pkg testdata/go-curated testdata/gcp -name go.mod | sort); do (cd "$$(dirname "$$gm")" && go list -export -deps ./... > /dev/null); done

zoo-dart-gen: ## write testdata/zoo-dart/exec/lib/cases.dart and the two pubspec.yaml of the Dart zoo (generated, not committed) from the directories of the cells and of the skeleton packages
	go test ./cmd/rivus -run '^TestZooDartGenerate$$' -count=1 -update

