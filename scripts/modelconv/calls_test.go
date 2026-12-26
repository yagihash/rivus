package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

const receivers = `package main

import (
	"net/http"
	"os"
)

type handler func(string)

func (h handler) Handle(s string) {}

type named struct{ h handler }

func (n named) Handle(s string) {}

func funcReceiver(w http.ResponseWriter, r *http.Request) {
	handler(func(s string) { os.Open(s) }).Handle(r.FormValue("q"))
}

func structReceiver(w http.ResponseWriter, r *http.Request) {
	named{func(s string) { os.Open(s) }}.Handle(r.FormValue("q"))
}

func main() {}
`

// A method of a function type calls its receiver: what it is given reaches the sink in the closure that the method is
// called on, and does not where the row says that another operand is called.
func TestConvertedCallsTheReceiver(t *testing.T) {
	prog, code := loaded(t, receivers)
	embedded, _, _ := readBack(t)
	for _, c := range []struct {
		symbol, fn string
		found      bool
		noted      bool // the function that was to be called is not known
	}{
		{"(example.com/app.handler).Handle", "recv", true, false},
		{"(example.com/app.handler).Handle", "arg0", false, true},
		// the type of a receiver is not known where the file is read: what is not a function is said by the analysis
		{"(example.com/app.named).Handle", "recv", false, true},
	} {
		t.Run(c.symbol+" "+c.fn, func(t *testing.T) {
			made := madeSet("go", model.Propagator{Symbol: c.symbol, Pure: true,
				Calls: []model.CallRow{{Fn: c.fn, Params: new(1), With: model.WithList{"arg0"}}}})
			all, read := convertAndRead(t, []*model.RuleSet{made})
			if len(all[0].left) > 0 {
				t.Fatalf("not converted: %v", all[0].left)
			}
			findings, notes := analyzed(t, prog, code, slices.Concat(embedded, read))
			if found := slices.ContainsFunc(findings, func(f string) bool { return strings.Contains(f, `"symbol":"os.Open"`) }); found != c.found {
				t.Errorf("finding at os.Open: %v, want %v: %v", found, c.found, findings)
			}
			said := slices.DeleteFunc(slices.Clone(notes), func(n string) bool { return !strings.Contains(n, "the function given to "+c.symbol) })
			if (len(said) > 0) != c.noted {
				t.Errorf("notes of the function that is called: %v, want one: %v", said, c.noted)
			}
		})
	}
}
