# make/35-scale.mk: the watch on the scale of the analysis

.PHONY: scale-watch

scale-watch: build ## run rivus on the inputs of goscalegen at N, 2N, 4N for each shape of scripts/scalecmp/shapes.json; the ratio of a doubling of the counts of work is gated (exit 1 when over the limit; the time and memory are only written down). SCALE_JSON=<file> keeps the JSON, SCALE_ONLY=a,b measures some shapes
	go run ./scripts/scalecmp -rivus "$(CURDIR)/rivus" $(if $(SCALE_JSON),-json "$(SCALE_JSON)") $(if $(SCALE_ONLY),-only "$(SCALE_ONLY)")
