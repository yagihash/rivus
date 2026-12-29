package modelfile_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/packs"
)

// Every position that a bundled sink has can be written in used_as, and comes back as the same parts of the call.
func TestPlacesOfTheBundledSinks(t *testing.T) {
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	packed, err := packs.AllSets()
	if err != nil {
		t.Fatal(err)
	}
	var parts, named int
	for _, set := range append(sets, packed...) {
		for _, s := range set.Sinks {
			// the positions of s as used_as writes them
			var at []string
			for _, a := range s.Args {
				// model.NoArgs, of a sink that takes only the receiver, is not a position
				if s.Field == "" && a >= 0 {
					at = append(at, fmt.Sprintf("arg%d", a))
				}
			}
			for _, n := range s.Named {
				if s.Field == "" {
					at = append(at, "named."+n)
				}
				named++
			}
			if s.WholeRecv() {
				at = append(at, "recv")
			}
			for _, k := range s.Varargs.Index {
				at = append(at, fmt.Sprintf("vararg%d", k))
			}
			if s.Varargs.All {
				at = append(at, "varargs")
			}
			for _, p := range s.PartList() {
				base := "recv"
				switch {
				case p.Named != "":
					base = "named." + p.Named
				case p.Arg != nil:
					base = fmt.Sprintf("arg%d", *p.Arg)
				}
				if !strings.HasPrefix(p.Field, "[]") {
					base += "."
				}
				at = append(at, base+p.Field)
				parts++
			}
			if len(at) == 0 {
				at = []string{"args"}
			}

			var places []modelfile.SinkPlace
			for _, text := range at {
				p, code, why := modelfile.ParsePosition(text, modelfile.SlotUseAt)
				if code != "" {
					t.Fatalf("%s: %s: %s", s.Symbol, text, why)
				}
				place, why := modelfile.PlaceOf(p)
				if why != "" {
					t.Fatalf("%s: %s: %s", s.Symbol, text, why)
				}
				places = append(places, place)
			}
			slices.SortFunc(places, modelfile.ComparePlaces)
			got, why := modelfile.SinkAt(places)
			if why != "" {
				t.Fatalf("%s: %v: %s", s.Symbol, at, why)
			}
			if !slices.Equal(got.WholeArgs(8), sorted(s.WholeArgs(8))) || got.WholeRecv() != s.WholeRecv() ||
				!slices.Equal(partTexts(got), partTexts(s)) || !slices.Equal(sorted(got.Named), sorted(s.Named)) && s.Field == "" ||
				!reflect.DeepEqual(got.Varargs, s.Varargs) {
				t.Errorf("%s: %v: got %+v, want %+v", s.Symbol, at, got, s)
			}
		}
	}
	if parts == 0 || named == 0 {
		t.Errorf("%d parts and %d named arguments were read: the bundled sinks have both", parts, named)
	}
}

func sorted[T interface{ int | string }](x []T) []T {
	out := slices.Clone(x)
	slices.Sort(out)
	return out
}

func partTexts(s model.Sink) []string {
	var out []string
	for _, p := range s.PartList() {
		arg := -1
		if p.Arg != nil {
			arg = *p.Arg
		}
		out = append(out, fmt.Sprintf("%d %t %s %s", arg, p.Recv, p.Named, p.Field))
	}
	slices.Sort(out)
	return out
}
