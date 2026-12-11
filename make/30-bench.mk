# make/30-bench.mk: the tables of the flows against rivus-bench

.PHONY: bench-go bench-dart bench bench-flow bench-baseline bench-baseline-default bench-calls

bench-go: build ## the table of how the flows of rivus agree with the ground truth of rivus-bench for Go, per kind of syntax (Markdown): BENCH=<checkout of rivus-bench> (or RIVUS_BENCH)
	@bench="$(or $(BENCH),$(RIVUS_BENCH))"; [ -n "$$bench" ] || { echo "make bench-go: BENCH=<checkout of rivus-bench> (or RIVUS_BENCH) is not set"; exit 1; }; \
	go run ./scripts/benchcmp -bench "$$bench" -rivus "$(CURDIR)/rivus" -lang go

bench-dart: build ## the same table for Dart (needs the Dart SDK, the Dart extractor of rivus, found as rivus does (`rivus setup dart` counts); it runs `dart pub get --offline` in fixtures/dart of the checkout of rivus-bench and so WRITES .dart_tool there; without the first two it says Dart was not run and stops): BENCH=<checkout of rivus-bench> (or RIVUS_BENCH), RIVUS_DART_EXTRACTOR
	@bench="$(or $(BENCH),$(RIVUS_BENCH))"; [ -n "$$bench" ] || { echo "make bench-dart: BENCH=<checkout of rivus-bench> (or RIVUS_BENCH) is not set"; exit 1; }; \
	go run ./scripts/benchcmp -bench "$$bench" -rivus "$(CURDIR)/rivus" -lang dart

bench: build ## the tables of Go and Dart, a table for each language (Markdown): BENCH=<checkout of rivus-bench> (or RIVUS_BENCH)
	@bench="$(or $(BENCH),$(RIVUS_BENCH))"; [ -n "$$bench" ] || { echo "make bench: BENCH=<checkout of rivus-bench> (or RIVUS_BENCH) is not set"; exit 1; }; \
	go run ./scripts/benchcmp -bench "$$bench" -rivus "$(CURDIR)/rivus" -lang go,dart

bench-flow: build ## the rows (rows.tsv) and the counts (summary.md) of the flow of values in BENCH_OUT (bench-out), with rivus-bench at the commit of scripts/bench/rivus-bench.version (RIVUS_BENCH=<checkout> to use yours; BENCH_LANGS=go,dart (the default; go,dart,rust adds Rust, which needs the pinned nightly and the Rust extractor))
	bash scripts/bench/flow.sh "$(or $(BENCH_OUT),bench-out)"

bench-baseline: ## rewrite the files of scripts/bench/baselines/flow (one per language) with the counts of the rows in BENCH_OUT (bench-out, from `make bench-flow`; the languages it does not hold are kept): commit the file in the change that made the numbers better
	@[ -s "$(or $(BENCH_OUT),bench-out)/rows.tsv" ] || { echo "make bench-baseline: run make bench-flow first ($(or $(BENCH_OUT),bench-out)/rows.tsv is missing)"; exit 1; }
	go run ./scripts/benchcmp ratchet -update -rows "$(or $(BENCH_OUT),bench-out)/rows.tsv" -baseline scripts/bench/baselines/flow

bench-baseline-default: ## rewrite the files of scripts/bench/baselines/flow-default (one per language) with the counts of BENCH_OUT/default/rows.tsv (the flow of values with the default flags: `BENCH_FLOW_FLAGS=default make bench-flow BENCH_OUT=bench-out/default`)
	@[ -s "$(or $(BENCH_OUT),bench-out)/default/rows.tsv" ] || { echo "make bench-baseline-default: run BENCH_FLOW_FLAGS=default make bench-flow BENCH_OUT=$(or $(BENCH_OUT),bench-out)/default first"; exit 1; }
	go run ./scripts/benchcmp ratchet -update -rows "$(or $(BENCH_OUT),bench-out)/default/rows.tsv" -baseline scripts/bench/baselines/flow-default

bench-calls: build ## the rows (calls.tsv), the counts (calls.json) and calls-summary.md of the call graph against the calls of rivus-bench in BENCH_OUT (bench-out), with rivus-bench at the commit of scripts/bench/rivus-bench.version (RIVUS_BENCH=<checkout> to use yours; BENCH_LANGS=go,dart (the default; go,dart,rust adds Rust, which needs the pinned nightly and the Rust extractor))
	bash scripts/bench/calls.sh "$(or $(BENCH_OUT),bench-out)"
