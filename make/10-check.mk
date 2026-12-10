# make/10-check.mk: setting up, building, checking and testing

.PHONY: setup build check test

# the extractors that `make test` needs (a language whose extractor is not there FAILS, it is not skipped)
RIVUS_DART ?= dart
RIVUS_RUST ?= $(CURDIR)/extractor/rust/target/debug/rivus-rust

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
	@bad="$$(gofmt -l cmd internal testdata scripts)"; if [ -n "$$bad" ]; then echo "gofmt: not formatted:"; echo "$$bad"; exit 1; fi
	go vet ./...
	go test -short -count=1 -p $(CHECK_P) -parallel $(CHECK_P) ./...

test: ## every test, with the Dart and Rust extractors (what CI runs on main)
	@command -v "$(firstword $(RIVUS_DART))" >/dev/null || { echo "make test: no dart ($(RIVUS_DART))"; exit 1; }
	@[ -x "$(RIVUS_RUST)" ] || { echo "make test: no Rust extractor at $(RIVUS_RUST) (in extractor/rust: RIVUS_EXTRACTOR_SRC_HASH=$$(go run ./scripts/extractor-hash rust) cargo build)"; exit 1; }
	go vet ./...
	RIVUS_DART="$(RIVUS_DART)" RIVUS_RUST="$(RIVUS_RUST)" RIVUS_REQUIRE_DART=1 RIVUS_REQUIRE_RUST=1 go test -count=1 -timeout 40m ./...
