package taint

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// checkOps are sanitizer operations for which the pairs and the list of operations give the same answer.
var checkOps = map[string]op{
	"html":     {drops: []string{"user_input"}, adds: []string{"html_escaped"}, scoped: true},
	"js":       {drops: []string{"user_input"}, adds: []string{"js_escaped"}, scoped: true},
	"json":     {drops: []string{"user_input"}, adds: []string{"json_escaped"}, scoped: true},
	"url":      {drops: []string{"user_input"}, adds: []string{"url_encoded"}, scoped: true},
	"env":      {drops: []string{"env"}, adds: []string{"env_escaped"}, scoped: true},
	"drop-all": {drops: []string{"*"}},
}

// otherOps are operations that no built-in row has, for which the two can differ (TestChecksDiffer).
var otherOps = map[string]op{
	"drop":     {drops: []string{"user_input"}},
	"replace":  {drops: []string{"user_input"}, adds: []string{"replaced"}},
	"two-adds": {drops: []string{"user_input"}, adds: []string{"a", "b"}, scoped: true},
	"two-from": {drops: []string{"env", "user_input"}, adds: []string{"quoted"}, scoped: true},
}

func checkRules(t *testing.T) *model.Rules {
	t.Helper()
	var y strings.Builder
	y.WriteString("ruleset: t@1\nsanitizers:\n")
	for _, ops := range []map[string]op{checkOps, otherOps} {
		for name, o := range ops {
			y.WriteString("  - symbol: " + name + "\n    drops: [\"" + strings.Join(o.drops, "\", \"") + "\"]\n")
			if len(o.adds) > 0 {
				y.WriteString("    adds: [" + strings.Join(o.adds, ", ") + "]\n")
			}
			if o.scoped {
				y.WriteString("    neutralises: []\n")
			}
		}
	}
	rs, err := model.Parse(strings.NewReader(y.String()), "t.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return model.Merge(rs)
}

func anyOp(name string) op {
	if o, ok := checkOps[name]; ok {
		return o
	}
	return otherOps[name]
}

// listAnswer is the labels that the list of operations of a parameter's element leaves of a value of the label.
func listAnswer(label string, seq []string, rules *model.Rules) string {
	mods := ""
	for _, n := range seq {
		mods = joinMods(mods, encodeOp(anyOp(n)))
	}
	var out []string
	for _, e := range applyMods(RealElem(label, "o"), mods, rules) {
		out = append(out, e.Label())
	}
	slices.Sort(out)
	return strings.Join(slices.Compact(out), " ")
}

func composed(seq []string) checkID {
	var c checkID
	for _, n := range seq {
		c = c.then(checkOfOp(anyOp(n)))
	}
	return c
}

func pairAnswer(label string, c checkID) string {
	l, ok := markedLabel(label, c.apply(nil))
	if !ok {
		return ""
	}
	return l
}

func TestChecksAnswerAsTheListOfOperations(t *testing.T) {
	rules := checkRules(t)
	names := make([]string, 0, len(checkOps))
	for n := range checkOps {
		names = append(names, n)
	}
	slices.Sort(names)

	seqs := [][]string{nil}
	for i := 0; i < len(seqs); i++ {
		if len(seqs[i]) < maxOps {
			for _, n := range names {
				seqs = append(seqs, append(slices.Clip(seqs[i]), n))
			}
		}
	}
	if want := 1 + 6 + 36 + 216 + 1296; len(seqs) != want {
		t.Fatalf("%d sequences, want %d", len(seqs), want)
	}
	for _, seq := range seqs {
		c := composed(seq)
		for _, label := range []string{"user_input", "env", "db"} {
			if got, want := pairAnswer(label, c), listAnswer(label, seq, rules); got != want {
				t.Errorf("%v on %s: pair %q, list %q", seq, label, got, want)
			}
		}
		// cut in two anywhere, the two pairs composed are the same pair
		for i := range len(seq) + 1 {
			if got := composed(seq[:i]).then(composed(seq[i:])); got != c {
				t.Errorf("%v cut at %d: pair %d, want %d", seq, i, got, c)
			}
		}
	}
}

// Where the answers differ: the list forgets what comes after its first maxOps operations, and a pair has no order.
func TestChecksDiffer(t *testing.T) {
	rules := checkRules(t)
	for _, tt := range []struct {
		seq        string
		list, pair string
	}{
		{"html js json url drop-all", "html_escaped&js_escaped&json_escaped&url_encoded", ""},
		{"html js html js json", "html_escaped&js_escaped", "html_escaped&js_escaped&json_escaped"},
		{"html drop", "html_escaped", ""},
		{"html replace", "html_escaped", "html_escaped&replaced"},
		{"replace html", "replaced", "html_escaped&replaced"},
		{"two-adds", "a b", "a&b"},
		{"two-from env", "env_escaped&quoted", "quoted"},
	} {
		seq := strings.Fields(tt.seq)
		if got := listAnswer("user_input", seq, rules); got != tt.list {
			t.Errorf("%s: list %q, want %q", tt.seq, got, tt.list)
		}
		if got := pairAnswer("user_input", composed(seq)); got != tt.pair {
			t.Errorf("%s: pair %q, want %q", tt.seq, got, tt.pair)
		}
	}
}

func TestChecksAddedAndRemovedManyTimes(t *testing.T) {
	escape := checkOfOp(checkOps["url"])
	unescape := newCheck([]string{"url_encoded"}, nil)
	html := checkOfOp(checkOps["html"])

	c := html
	for i := range 8 {
		c = c.then(escape)
		if got := pairAnswer("user_input", c); got != "html_escaped&url_encoded" {
			t.Fatalf("round %d, escaped: %q", i, got)
		}
		c = c.then(unescape)
		if got := pairAnswer("user_input", c); got != "html_escaped" {
			t.Fatalf("round %d, unescaped: %q", i, got)
		}
	}
	// removing also takes the mark that the value had before the pair, as the actual value of a caller does
	before := escape.apply(nil)
	if l, _ := markedLabel("user_input", c.apply(before)); l != "html_escaped" {
		t.Errorf("unescape of the caller's mark: %q", l)
	}
	if got := unescape.then(unescape); got != unescape {
		t.Errorf("removing twice: pair %d, want %d", got, unescape)
	}
}

func TestJoinChecksKeepsThePairsApart(t *testing.T) {
	a, b := checkOfOp(checkOps["html"]), checkOfOp(checkOps["js"])
	got := joinChecks([]checkID{a, 0}, []checkID{b, a})
	want := []checkID{0, a, b}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("join: %v, want %v", got, want)
	}
}
