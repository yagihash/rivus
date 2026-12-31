package taint

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// Each function of testdata/dart/cases/thrownnotes whose name ends in N gives the Dart SDK a value in a try whose exception
// is read, and has the note; those that end in C, and the rest, have none.
func TestDartSDKExceptionThatIsReadIsNoted(t *testing.T) {
	f, err := os.Open("../../testdata/ir/dart_thrownnotes.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	prog, err := ir.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	rules := testutil.Layered(t, nil, "../../testdata/dart/cases/thrownnotes/rules.yaml", "../../testdata/dart/cases/thrownnotes/rules.rules.yaml")
	res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, Options{}).Run()
	var got []string
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnsupported && strings.HasPrefix(u.Detail, "an exception thrown by ") {
			if name := u.Func[strings.LastIndex(u.Func, "#")+1:]; !slices.Contains(got, name) {
				got = append(got, name)
			}
		}
	}
	slices.Sort(got)
	want := []string{
		"callbackRowN", "capturedN", "codecReviverN", "dynamicParamN", "encodesN", "futureN", "heldCodecN", "messageN", "printedN",
		"rethrownToReaderN", "returnsException", "reviverN", "sourceN", "throughFinallyN", "toStringN", "typeNotTakenN",
		"unknownReviverN", "wrappedN",
	}
	if !slices.Equal(got, want) {
		t.Errorf("notes in %v, want %v", got, want)
	}
}
