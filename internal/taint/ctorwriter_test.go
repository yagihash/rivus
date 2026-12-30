package taint

import "testing"

// A write through an object that a function made of the interface it was given reaches what the caller put in
// (testdata/go/cases/ctorwriter). The callers that do not know what the field holds keep the note at the write.
func TestWriteThroughAnInterfaceThatAConstructorKeeps(t *testing.T) {
	checkCase(t, "ctorwriter")
	res, _ := runCase(t, "ctorwriter")
	for _, f := range res.Findings {
		if f.Category == "xss" {
			t.Errorf("xss at line %d: a writer in a field is not told to be a response", f.Sink.Position.Line)
		}
	}
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnsupported && u.Detail == writerFieldDetail && u.Func == "(*example.com/cases/cases/ctorwriter.W).WriteString" {
			return
		}
	}
	t.Error("no note at the write into the writer held in the field")
}
