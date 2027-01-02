package taint

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// linkedTreeModule is a tree whose nodes point at their parent, at their children and at n single children, with an
// insert that walks down it in a loop and splits a node on the way.
func linkedTreeModule(n int) string {
	var fields, params, keep, curArgs, nils, reparent, clear, find, place, walk strings.Builder
	for i := range n {
		c := fmt.Sprintf("c%d", i)
		fmt.Fprintf(&fields, "\t%s *node\n", c)
		fmt.Fprintf(&params, ", %s *node", c)
		fmt.Fprintf(&keep, ", %s: %s", c, c)
		fmt.Fprintf(&curArgs, ", cur.%s", c)
		nils.WriteString(", nil")
		fmt.Fprintf(&reparent, "\t\t\tif cur.%s != nil {\n\t\t\t\tcur.%s.parent = n\n\t\t\t}\n", c, c)
		fmt.Fprintf(&clear, "\t\t\tcur.%s = nil\n", c)
		fmt.Fprintf(&find, "\tif n.%s != nil && l == %d {\n\t\treturn n.%s\n\t}\n", c, 40+i, c)
		fmt.Fprintf(&place, "\t\t\tcase %d:\n\t\t\t\tcur.%s = n\n", i+1, c)
		fmt.Fprintf(&walk, "\tif n.%s != nil {\n\t\twalk(n.%s)\n\t}\n", c, c)
	}
	return `package zz

func src(id string) string { return "<" + id + ">" }

func sink(n int, s string) { println(n, s) }

func main() {
	t := &tree{root: &node{ms: &methods{}}}
	t.Insert(0, "/users", 0, &handler{name: src("1")})
	t.Insert(0, "/us", 0, &handler{name: src("2")})
	t.Insert(0, "/u"+src("3"), 0, &handler{name: "x"})
	walk(t.root)
}

func walk(n *node) {
	sink(1, n.prefix)
	sink(2, n.orig)
	if n.ms.get != nil {
		sink(3, n.ms.get.name)
	}
	if n.parent != nil {
		sink(4, n.parent.orig)
	}
	for _, c := range n.kids {
		walk(c)
	}
` + walk.String() + `}

type handler struct {
	name  string
	names []string
}

type methods struct{ get, put *handler }

type node struct {
	parent *node
` + fields.String() + `	kids   []*node
	ms     *methods
	nf     *handler
	prefix string
	orig   string
}

type tree struct{ root *node }

func newNode(prefix string, parent *node, kids []*node, orig string, ms *methods, nf *handler` + params.String() + `) *node {
	return &node{prefix: prefix, parent: parent, kids: kids, orig: orig, ms: ms, nf: nf` + keep.String() + `}
}

func (n *node) addKid(c *node) { n.kids = append(n.kids, c) }

func (n *node) find(l byte) *node {
	for _, c := range n.kids {
		if c.prefix[0] == l {
			return c
		}
	}
` + find.String() + `	return nil
}

func (n *node) addMethod(m int, h *handler) {
	switch m {
	case 0:
		n.ms.get = h
	case 1:
		n.ms.put = h
	}
}

func (t *tree) Insert(m int, path string, kind int, h *handler) {
	cur := t.root
	search := path
	for {
		l := 0
		for ; l < len(search) && l < len(cur.prefix) && search[l] == cur.prefix[l]; l++ {
		}
		if l == 0 {
			cur.prefix = search
			cur.addMethod(m, h)
			cur.orig = h.name
		} else if l < len(cur.prefix) {
			n := newNode(cur.prefix[l:], cur, cur.kids, cur.orig, cur.ms, cur.nf` + curArgs.String() + `)
			for _, child := range cur.kids {
				child.parent = n
			}
` + reparent.String() + `			cur.prefix = cur.prefix[:l]
			cur.kids = nil
			cur.orig = ""
			cur.ms = new(methods)
			cur.nf = nil
` + clear.String() + `			cur.addKid(n)
			if l == len(search) {
				cur.addMethod(m, h)
				cur.orig = h.name
			} else {
				n = newNode(search[l:], cur, nil, "", new(methods), nil` + nils.String() + `)
				n.addMethod(m, h)
				n.orig = h.name
				cur.addKid(n)
			}
		} else if l < len(search) {
			search = search[l:]
			if c := cur.find(search[0]); c != nil {
				cur = c
				continue
			}
			n := newNode(search, cur, nil, h.name, new(methods), nil` + nils.String() + `)
			n.addMethod(m, h)
			switch kind {
` + place.String() + `			default:
				cur.addKid(n)
			}
		} else {
			cur.addMethod(m, h)
			cur.orig = h.name
		}
		return
	}
}
`
}

// The work for a tree that links its nodes both ways is bounded: the paths that the walk of its links writes below a
// string or through a step that a node does not have are not a place each. The bounds are well above what the work is and
// below what it was with a place for each such path.
func TestWorkOnALinkedTreeIsBounded(t *testing.T) {
	rules := model.Merge(layeredSets(t, map[string]string{"m.yaml": aliasHeavyModel, "rules.yaml": outSinkRules})...)
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		fields int
		most   int64
	}{{1, 30_000}, {2, 55_000}} {
		res := runGo(t, linkedTreeModule(c.fields), rules, nil, 1)
		st := res.Stats
		// the nodes are not told apart, so each of the 3 sources is at each of the 4 sinks
		if len(res.Findings) != 12 {
			t.Errorf("%d single children: %d findings, want 12", c.fields, len(res.Findings))
		}
		t.Logf("%d single children: %d adds", c.fields, st.AddsTotal)
		if st.AddsTotal > c.most {
			t.Errorf("%d single children: %d adds, want at most %d", c.fields, st.AddsTotal, c.most)
		}
	}
}
