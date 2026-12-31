package main

import (
	"slices"
	"strings"
	"testing"
)

// An abstract field (testdata/dart/cases/abstractfield) has no storage: a read or a write through the type that declares it
// reaches the getter, setter or field that implements it.
func TestDartAbstractField(t *testing.T) {
	t.Parallel()
	name := func(f string) string { return f[strings.LastIndex(f, "#")+1:] }
	var got []string
	for _, f := range dartFixture(t, "abstractfield").analyze(t, nil).Findings {
		got = append(got, name(f.Source.Func)+" -> "+name(f.Sink.Func))
	}
	slices.Sort(got)
	// the functions named ctrl... read another member than the one that was given the value
	want := []string{
		"AImpl.data -> viaAbstractBase",
		"DataGetter.data -> viaMixinGetter",
		"MixGetter.data -> viaBothGetter",
		"WithField.new -> viaMixinField",
		"viaBothField -> viaBothField",
		"viaDeclaredExtends -> viaDeclaredExtends",
		"viaExtends -> viaExtends",
		"viaField -> viaField",
		"viaGetter -> viaGetter",
		"viaNoImpl -> viaNoImpl",
		"viaNsm -> viaNsm",
		"viaPrimary -> viaPrimary",
		"viaRedeclared -> viaRedeclared",
		"viaSetter -> CSet.data=",
		"viaStore -> viaStore",
	}
	if got = slices.Compact(got); !slices.Equal(got, want) {
		t.Errorf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
