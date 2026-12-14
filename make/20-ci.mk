# make/20-ci.mk: the commands CI uses to shard the tests

.PHONY: shard-check test-shard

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
	go test -v $${SHORT:+"$$SHORT"} -timeout 30m -run "$$regex" ./cmd/rivus
