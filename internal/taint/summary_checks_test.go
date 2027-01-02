package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A walk that writes into a tree: the node it stands at may be any of its kinds of children, so what the callee
// writes goes to all of them, for each element it writes.
const treeInsert = `package zz

type node struct {
	param, any *node
	static     []*node
	a, b, c, d, e, f, g, h string
}

func src(string) string { return "" }
func sink(int, string)  {}

func fill(n *node, p, q, r, s, t, u, v, w string) {
	n.a = p + q + r + s + t + u + v + w
}

func insert(root *node, path, v string) {
	cur := root
	for _, r := range path {
		var next *node
		switch r {
		case ':':
			next = cur.param
		case '*':
			next = cur.any
		default:
			next = cur.static[0]
		}
		fill(next, v, v, v, v, v, v, v, v)
		cur = next
	}
}

func main() {
	root := &node{}
	insert(root, "/a/:b/*", src("v"))
	sink(1, root.param.any.a)
}
`

// The places of a destination list are worked out once, however many elements are asked about them; and the number of
// destinations looked at stays what it is.
func TestDestinationsAreWorkedOutOnceForAList(t *testing.T) {
	analyze := func(src string) (checked, placed int) {
		l := loadModule(t, src)
		rules := model.Merge(layeredSets(t, map[string]string{"m.yaml": aliasHeavyModel, "rules.yaml": outSinkRules})...)
		if err := rules.Validate(); err != nil {
			t.Fatal(err)
		}
		e := l.engine(l.sites(rules), rules, DefaultOptions())
		if res := e.Run(); len(res.Findings) == 0 {
			t.Fatal("no finding: the walk does not write the tree")
		}
		return e.dstsChecked, e.dstsPlaced
	}
	checked, placed := analyze(treeInsert)
	// the callee writes one of its parameters only: one element for the same destinations
	one := strings.Replace(treeInsert, "n.a = p + q + r + s + t + u + v + w", "n.a = p", 1)
	_, placedForOne := analyze(one)
	t.Logf("checked %d, placed %d, placed for one element %d", checked, placed, placedForOne)
	if placedForOne == 0 || placed != placedForOne {
		t.Errorf("%d destinations worked out for eight elements and %d for one: they are worked out again for the elements", placed, placedForOne)
	}
	const most = 100 // 73 when this was written
	if checked > most {
		t.Errorf("%d destinations checked, at most %d expected", checked, most)
	}
}
