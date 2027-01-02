package main

import (
	"slices"
	"strings"
	"testing"
)

// A `late` initializer runs at the first read (testdata/dart/cases/lateinit): what is set between the creation of the object
// (the declaration of the local) and the read is what it takes.
func TestDartLateInitializer(t *testing.T) {
	t.Parallel()
	var got []string
	report := dartFixture(t, "lateinit").analyze(t, nil)
	// a mixin of another file whose initializers are all `late` has none that a constructor would have to run
	for _, u := range report.Uncertainties {
		if u.Kind == "unsupported_construct" {
			t.Errorf("note: %s", u.Detail)
		}
	}
	for _, f := range report.Findings {
		fn := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
		// a sink in a closure or an initializer is the one of the function named first
		got = append(got, strings.SplitN(fn, "$", 2)[0])
	}
	slices.Sort(got)
	want := []string{
		"Effect.n",
		"assignedF",
		"byNameF",
		"closureF",
		"dynamicF",
		"inheritedF",
		"itemsF",
		"localCallF",
		"localElementF",
		"localF",
		"localSharedF",
		"loopF",
		"mixedF",
		"noInitializerF",
		"onceAliasF",
		"onceMadeF",
		"onceParameterF",
		"onceThisF",
		"otherMixedF",
		"overriddenF",
		"partsF",
		"plainF",
		"privateF",
		"readInClosureF",
		"readThroughAnotherF",
		"readTitled",
		"sourceOverwrittenFieldC", // more than what runs, see the fixture
		"stateF",
		"staticF",
		"topLevelF",
		"upperF",
		"viaMethodF",
		"viaThisF",
		"writtenByClosureInInitializerF",
		"writtenByInitializerF",
	}
	if got = slices.Compact(got); !slices.Equal(got, want) {
		t.Errorf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
