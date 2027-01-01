package taint

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The values of different kinds in one container are told apart by their constant kind field (testdata/go/cases/kindtag): a
// function whose name ends in F has a flow that must be found, and one that ends in C has none.
func TestCaseKindTag(t *testing.T) {
	found := kindTagFound(t, "./cases/kindtag")
	if notes := found["LocalF"]; slices.Contains(notes, KindContainerImprecision) {
		t.Errorf("LocalF: a variable in no container has the note of the elements: %v", notes)
	}
	for _, n := range []string{
		"SwitchC", "OverwriteC", "OverwriteCopyC", "OverwriteParamC", "KeyedC",
		"PushReadC", "ArgKindC", "PassedKindC", "ReaderC", "OwnInterfaceC", "PrintlnC",
		"DeepSliceC", "DeepFieldC",
		"AppendedOneC", "AppendedTwoC", "AppendedMoreC", "AppendedLoopC", "AppendedMadeC", "AppendedCutC",
	} {
		if _, ok := found[n]; ok {
			t.Errorf("%s: a flow that is not there is reported", n)
		}
	}
	for _, n := range []string{
		"SwitchF", "OutsideF", "ElseF", "UnknownKindF", "ZeroKindF", "RefillF", "RefillBetweenF", "AddrF", "ConvertF",
		"LateKindF", "CalleeKindF", "ReflectF", "JSONF", "EmbedF", "ModelF", "PassF", "KeyedCopyF",
		"SeveralKindsF", "OneKindF", "QueueF", "MadeF", "WholeF", "PointerF", "ReassignF", "LocalF",
		"PushUnknownKindF", "ArgKindF", "ArgKindOutsideF", "ArgKindUncomparedF", "ArgKindRuntimeF",
		"JSONConnF", "SliceF", "EmbeddedConnF", "GivenF", "ChanF", "BareChanF", "MapF", "FuncF", "MadeFuncF", "PutF", "MaybeF", "MethodF", "AnyFieldF", "AnyPointerF",
		"DeepSliceF", "DeepFieldF",
		"AppendedOneF", "AppendedOneOutsideF", "AppendedOneUnknownKindF",
		"AppendedTwoF", "AppendedTwoOutsideF", "AppendedTwoUnknownKindF",
		"AppendedMoreF", "AppendedMoreOutsideF", "AppendedMoreUnknownKindF",
		"AppendedLoopF", "AppendedLoopOutsideF", "AppendedLoopUnknownKindF",
		"AppendedMadeF", "AppendedMadeOutsideF", "AppendedMadeUnknownKindF",
		"AppendedCutF", "AppendedCutOutsideF", "AppendedCutUnknownKindF",
		"BranchKindF", "NotEqualF", "OtherFieldF", "OtherObjectF", "HeldVarF", "GivenVarF", "PointedF", "HeldObjectF", "MapFieldF",
	} {
		if _, ok := found[n]; !ok {
			t.Errorf("%s: a flow is lost", n)
		}
	}
}

// Reflection that writes through an unexported field (testdata/go/cases/kindtagunsafe) gives the tags up.
func TestCaseKindTagUnsafeReflect(t *testing.T) {
	if _, ok := kindTagFound(t, "./cases/kindtagunsafe")["UnsafeAddrF"]; !ok {
		t.Error("UnsafeAddrF: a flow is lost")
	}
}

// A number is read from every kind also in the arm of one (NumberMixed): with -numeric-taint the number of another kind is
// reported there, with the note of the elements; without it a number is followed to no sink. The string beside it is
// narrowed both times.
func TestCaseKindTagNumber(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/kindtag")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	for numeric, want := range map[bool]int{false: 0, true: 1} {
		opts := DefaultOptions()
		opts.NumericTaint = numeric
		var got []*Finding
		for _, f := range prog.engine(prog.sites(rules), rules, opts).Run().Findings {
			if strings.HasSuffix(f.Source.Func, ".NumberMixed") {
				got = append(got, f)
			}
		}
		if len(got) != want {
			t.Errorf("numeric=%v: %d findings, want %d", numeric, len(got), want)
			continue
		}
		for _, f := range got {
			if !slices.ContainsFunc(f.Uncertainties, func(u *Uncertainty) bool { return u.Kind == KindContainerImprecision }) {
				t.Errorf("numeric=%v: the mixed number has no note of the elements: %v", numeric, f.Uncertainties)
			}
		}
	}
}

// In a library an exported kind field may be written by the code that uses it (testdata/go/cases/kindtaglib, loaded alone:
// a main package beside it would make it a program).
func TestCaseKindTagLibrary(t *testing.T) {
	if _, ok := kindTagFound(t, "./cases/kindtaglib")["CallbackF"]; !ok {
		t.Error("CallbackF: a flow is lost")
	}
}

// kindTagFound are the functions of the case whose source reaches a sink, with the kinds of the notes of their findings.
func kindTagFound(t *testing.T, pattern string) map[string][]string {
	t.Helper()
	prog := loadIR(t, testutil.Testdata(), pattern)
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	found := map[string][]string{}
	for _, f := range prog.engine(prog.sites(rules), rules, DefaultOptions()).Run().Findings {
		n := f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]
		found[n] = append(found[n], "")
		for _, u := range f.Uncertainties {
			found[n] = append(found[n], u.Kind)
		}
	}
	return found
}
