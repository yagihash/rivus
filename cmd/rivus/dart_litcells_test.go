package main

import (
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// The elements of a Dart list literal with an `if`, an `if case`, a `?x` or a `for` element are told apart when the list stays in the
// function that makes it (extractor/dart/lib/elemidx.dart; so are the keys of a map literal with constant integer keys: lib/mapcells.dart), and the read of a `for` over one of a few lists of at most one element has
// no note of the order (internal/taint/seqdart.go): testdata/dart/cases/litcells. A function that ends in N has the finding without
// container_element_imprecision, one that ends in U has it, one that ends in C has no finding. Both without and with -numeric-taint.
func TestDartLiteralCells(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "litcells")
	src := fx.read(t, "litcells.dart", "mapcells.dart", "mapkv.dart", "constfold.dart")
	cases := regexp.MustCompile(`(?m)^(?:void|Future<void>) (\w+[NUC])\(`).FindAllStringSubmatch(src, -1)
	if len(cases) < 10 {
		t.Fatalf("only %d cases read from the fixture", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		rep := fx.analyze(t, flags)
		seen := map[string]bool{}
		noted := map[string]bool{}
		for _, f := range rep.Findings {
			name := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
			seen[name] = true
			for _, u := range f.Uncertainties {
				noted[name] = noted[name] || u.Kind == taint.KindContainerImprecision
			}
		}
		for _, m := range cases {
			name := m[1]
			switch name[len(name)-1] {
			case 'C':
				if seen[name] {
					t.Errorf("%v: %s: a finding on a flow that is not there", flags, name)
				}
			case 'N':
				if !seen[name] {
					t.Errorf("%v: %s: no finding: the case has a flow", flags, name)
				} else if noted[name] {
					t.Errorf("%v: %s: container_element_imprecision on a flow whose elements are told apart", flags, name)
				}
			case 'U':
				if !seen[name] {
					t.Errorf("%v: %s: no finding: the case has a flow", flags, name)
				} else if !noted[name] {
					t.Errorf("%v: %s: no container_element_imprecision on a flow whose elements are not told apart", flags, name)
				}
			}
		}
	}
}
