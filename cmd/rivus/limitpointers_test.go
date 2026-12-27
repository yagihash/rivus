package main

import (
	"fmt"
	"strings"
	"testing"
)

// maxAliasOuts: a summary says up to 32 places that hold a pointer to a package variable or a parameter.
func TestLimitNoteAliases(t *testing.T) {
	t.Parallel()
	for _, n := range []int{32, 33} {
		var b strings.Builder
		b.WriteString(limitHeader)
		b.WriteString("type T struct{ v string }\n\n")
		for i := range n {
			fmt.Fprintf(&b, "var g%02d T\nfunc sink%02d() { exec.Command(g%02d.v).Run() }\n", i, i, i)
		}
		b.WriteString("func pick(i int) *T {\n\tswitch i {\n")
		for i := range n - 1 {
			fmt.Fprintf(&b, "\tcase %d:\n\t\treturn &g%02d\n", i, i)
		}
		fmt.Fprintf(&b, "\t}\n\treturn &g%02d\n}\n", n-1)
		b.WriteString("func h(w http.ResponseWriter, r *http.Request) {\n\tpick(len(r.Method)).v = r.FormValue(\"x\")\n")
		for i := range n {
			fmt.Fprintf(&b, "\tsink%02d()\n", i)
		}
		b.WriteString("}\nfunc main() { http.HandleFunc(\"/\", h) }\n")
		r := limitAnalyze(t, b.String())
		last := fmt.Sprintf("sink%02d", n-1)
		noted := r.noted("depth_limit", "", "alias_limit: in 1 functions")
		if n <= 32 {
			if !r.found(last) || noted {
				t.Errorf("%d variables: found %v, noted %v", n, r.found(last), noted)
			}
			continue
		}
		if r.found(last) {
			t.Errorf("%d variables: the limit did not drop the flow", n)
		}
		if !noted {
			t.Errorf("%d variables: no note: %+v", n, r.Uncertainties)
		}
	}
}

// A write through pointers is followed to 64 places (mirror): here the field of one object may be any of n objects, and
// the value is written one more pointer below each.
func TestLimitNoteMirroredCells(t *testing.T) {
	t.Parallel()
	for _, n := range []int{30, 40} {
		var b strings.Builder
		b.WriteString(limitHeader)
		b.WriteString("type U struct{ v string }\ntype T struct{ q *U }\ntype W struct{ p *T }\n\n")
		b.WriteString("func set(w *W, s string) { w.p.q.v = s }\n")
		for i := range n {
			fmt.Fprintf(&b, "func sink%02d(u *U) { exec.Command(u.v).Run() }\n", i)
		}
		b.WriteString("func h(rw http.ResponseWriter, r *http.Request) {\n\tw := &W{}\n")
		for i := range n {
			fmt.Fprintf(&b, "\tu%d := &U{}\n\tif os.Getenv(\"A%d\") != \"\" {\n\t\tw.p = &T{q: u%d}\n\t}\n", i, i, i)
		}
		b.WriteString("\tset(w, r.FormValue(\"x\"))\n")
		for i := range n {
			fmt.Fprintf(&b, "\tsink%02d(u%d)\n", i, i)
		}
		b.WriteString("}\nfunc main() { http.HandleFunc(\"/\", h) }\n")
		r := limitAnalyze(t, b.String())
		found := 0
		for i := range n {
			if r.found(fmt.Sprintf("sink%02d", i)) {
				found++
			}
		}
		noted := r.noted("depth_limit", "", "mirror_limit: in ")
		if n <= 30 {
			if found != n || noted {
				t.Errorf("%d objects: found %d, noted %v", n, found, noted)
			}
			continue
		}
		if found == n {
			t.Errorf("%d objects: the limit did not drop a flow", n)
		}
		if !noted {
			t.Errorf("%d objects: no note: %+v", n, r.Uncertainties)
		}
	}
}

// maxPtrCutHops: a write below a cut at depth -k is followed through a few of the pointers that hold what is below the cut.
func TestLimitNoteWriteBelowACut(t *testing.T) {
	t.Parallel()
	for _, n := range []int{4, 7} {
		var b strings.Builder
		b.WriteString(limitHeader)
		b.WriteString("type L struct{ last string }\n")
		prev, value, path := "L", "l", ""
		for i := 1; i <= n; i++ {
			fmt.Fprintf(&b, "type S%d struct{ f%d *%s }\n", i, i, prev)
			prev, value = fmt.Sprintf("S%d", i), fmt.Sprintf("&S%d{f%d: %s}", i, i, value)
			path = fmt.Sprintf(".f%d", i) + path
		}
		fmt.Fprintf(&b, "func set(ws []*S%d, m string) { ws[0]%s.last = m }\n", n, path)
		b.WriteString("func written(l *L) { exec.Command(l.last).Run() }\nfunc apart(l *L) { exec.Command(l.last).Run() }\n")
		b.WriteString("func h(w http.ResponseWriter, r *http.Request) {\n\tl, other := &L{}, &L{}\n")
		fmt.Fprintf(&b, "\tset([]*S%d{%s}, r.FormValue(\"x\"))\n\twritten(l)\n\tapart(other)\n}\n", n, value)
		b.WriteString("func main() { http.HandleFunc(\"/\", h) }\n")
		r := limitAnalyze(t, b.String(), "-k", "4")
		noted := r.noted("depth_limit", "", "ptr_cut_limit: in ")
		if r.found("apart") {
			t.Errorf("%d pointers: a flow to an object that no pointer of the list holds", n)
		}
		if n <= 4 {
			if !r.found("written") || noted {
				t.Errorf("%d pointers: found %v, noted %v", n, r.found("written"), noted)
			}
			continue
		}
		if r.found("written") {
			t.Errorf("%d pointers: the limit did not drop the flow", n)
		}
		if !noted {
			t.Errorf("%d pointers: no note: %+v", n, r.Uncertainties)
		}
	}
}

// A write through a pointer that was asserted out of an interface is a write to where it came from, however many branches
// joined it since.
func TestWriteThroughALongChainOfAssertedPointers(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	b.WriteString(limitHeader)
	b.WriteString("type T struct{ name, other string }\n")
	b.WriteString("func written(t *T) { exec.Command(t.name).Run() }\nfunc apart(t *T) { exec.Command(t.other).Run() }\n")
	b.WriteString("func h(w http.ResponseWriter, r *http.Request) {\n\tm := map[string]any{}\n\tm[\"a\"] = &T{}\n\tp := m[\"a\"].(*T)\n")
	for i := range 12 {
		fmt.Fprintf(&b, "\tif os.Getenv(\"A%d\") != \"\" {\n\t\tp = &T{}\n\t}\n", i)
	}
	b.WriteString("\tp.name = r.FormValue(\"x\")\n\tq := m[\"a\"].(*T)\n\twritten(q)\n\tapart(q)\n}\n")
	b.WriteString("func main() { http.HandleFunc(\"/\", h) }\n")
	r := limitAnalyze(t, b.String())
	if !r.found("written") {
		t.Errorf("no flow through twelve joins: %+v", r.Uncertainties)
	}
	if r.found("apart") {
		t.Errorf("a flow from another field")
	}
}
