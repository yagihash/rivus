package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

func TestFlowID(t *testing.T) {
	site := func(id, symbol, file string, line int) SiteRef {
		return SiteRef{ID: id, Symbol: symbol, Position: ir.Position{File: file, Line: line, Column: 3}}
	}
	src := site("src", "file:///one/bin/a.dart#f", "bin/a.dart", 2)
	sink := site("sink:x", "dart:io#Process.run", "bin/a.dart", 5)
	want := FlowID(src, sink)

	// the ID of a place holds its category, and the URI of a symbol the directory of the project
	if got := FlowID(site("other", "file:///two/bin/a.dart#f", "bin/a.dart", 2), site("sink:y", sink.Symbol, "bin/a.dart", 5)); got != want {
		t.Errorf("the same places give %q and %q", want, got)
	}
	for name, got := range map[string]string{
		"another sink line":   FlowID(src, site("sink:x", sink.Symbol, "bin/a.dart", 6)),
		"another source file": FlowID(site("src", src.Symbol, "bin/b.dart", 2), sink),
		"another symbol":      FlowID(src, site("sink:x", "dart:io#Process.start", "bin/a.dart", 5)),
		"swapped":             FlowID(sink, src),
	} {
		if got == want {
			t.Errorf("%s: the same number %q", name, got)
		}
	}
}
