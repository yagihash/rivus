package taint

import (
	"strings"
	"testing"
)

// Where a cut at the depth loses a flow through a captured value, the function in which the path was cut has a note.
func TestCapDepthCutIsNoted(t *testing.T) {
	res, _ := runCase(t, "caprec")
	found := map[int]bool{}
	for _, f := range res.Findings {
		found[f.Sink.Position.Line] = true
	}
	noted := map[string]bool{}
	for _, u := range res.Uncertainties {
		if u.Kind == KindDepthLimit && strings.HasPrefix(u.Detail, "capture_unbound: an access path through") {
			noted[u.Func[strings.LastIndexByte(u.Func, '.')+1:]] = true
		}
	}
	// the sink of each flow that is lost, and the function that the note of it names
	for sink, fn := range map[int]string{103: "holdNested", 164: "useW", 185: "emit"} {
		if found[sink] {
			t.Errorf("the flow to line %d is found: move it out of this list", sink)
		}
		if !noted[fn] {
			t.Errorf("no note names %s, where the flow to line %d is cut (notes: %v)", fn, sink, noted)
		}
	}
	for _, sink := range []int{35, 37, 55, 62, 81, 121, 143} {
		if !found[sink] {
			t.Errorf("the flow to line %d is not found", sink)
		}
	}
}
