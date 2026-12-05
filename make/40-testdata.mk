# make/40-testdata.mk: the commands for the fixtures of testdata

.PHONY: go-warm zoo-dart-gen

go-warm: ## compile the dependencies of every module of testdata into the build cache (the tests read them with `go list -export`: 14 s on a cold cache, 3 s on a warm one)
	@set -e; for gm in $$(find testdata/zoo-go testdata/zoo-go-pkg testdata/go-curated testdata/gcp -name go.mod | sort); do (cd "$$(dirname "$$gm")" && go list -export -deps ./... > /dev/null); done

zoo-dart-gen: ## write testdata/zoo-dart/exec/lib/cases.dart and the two pubspec.yaml of the Dart zoo (generated, not committed) from the directories of the cells and of the skeleton packages
	go test ./cmd/rivus -run '^TestZooDartGenerate$$' -count=1 -update

