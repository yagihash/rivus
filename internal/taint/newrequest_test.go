package taint

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The rows of http.NewRequest put each argument in the fields that it makes (testdata/go/cases/newrequest). The case has its own
// rules file: a sink on (*http.Client).Do, to see what the whole request holds.
func TestNewRequestFields(t *testing.T) {
	checkCaseRules(t, "newrequest", testutil.Layered(t, nil, filepath.Join(testutil.Testdata(), "rules.yaml"),
		filepath.Join(testutil.Testdata(), "rules.rules.yaml"), filepath.Join(testutil.Testdata(), "cases", "newrequest", "rules.yaml")))
}

// The length of the body is a number: it is followed with -numeric-taint alone.
func TestNewRequestContentLength(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/newrequest/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	opts := DefaultOptions()
	opts.NumericTaint = true
	res := prog.engine(prog.sites(rules), rules, opts).Run()
	if !slices.ContainsFunc(res.Findings, func(f *Finding) bool { return strings.Contains(f.Sink.Snippet, "q.ContentLength") }) {
		t.Errorf("no finding at q.ContentLength")
	}
}

// A field that the program never names is written by the rows that rivus ships, and by nothing else: the value is not written
// whole, which would give it to q.Proto.
func TestNewRequestFieldsNotNamedByTheProgram(t *testing.T) {
	checkCase(t, "newrequestunnamed")
	res, _ := runCase(t, "newrequestunnamed")
	if slices.ContainsFunc(res.Uncertainties, func(u *Uncertainty) bool { return u.Kind == KindFieldUnresolved }) {
		t.Errorf("a shipped row noted a field as unresolved")
	}
}

// A user's move keeps what it does with a name that the program does not have, in a row of its own or added to the shipped
// one: the value is written whole and the note says so.
func TestNewRequestUserMovesWriteWhole(t *testing.T) {
	for _, file := range []string{"newrequest_replaced.yaml", "newrequest_extended.yaml"} {
		t.Run(file, func(t *testing.T) {
			prog := loadIR(t, testutil.Testdata(), "./cases/newrequestunnamed/...")
			rules := testutil.Layered(t, nil, filepath.Join(testutil.Testdata(), "rules.yaml"),
				filepath.Join(testutil.Testdata(), "rules.rules.yaml"), filepath.Join("testdata", file))
			rules.Expand(prog.gossa, 0)
			res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
			if !slices.ContainsFunc(res.Uncertainties, func(u *Uncertainty) bool { return u.Kind == KindFieldUnresolved }) {
				t.Errorf("no field_unresolved note: %+v", res.Uncertainties)
			}
		})
	}
}
