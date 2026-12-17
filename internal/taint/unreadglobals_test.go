package taint

import (
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The flow through a variable that is read stays; the one that nobody reads is not carried.
func TestUnreadGlobalFlowsStay(t *testing.T) { checkCase(t, "unreadglobal") }

// The writer's summary tells a caller of the variable that some function reads, and says nothing of the one that nobody
// reads (so a group of functions that call one another does not gather what they write to it), and no uncertainty is
// added for it (the finding and the uncertainties of the program are the same as without the drop).
func TestUnreadGlobalIsNotInTheSummary(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/unreadglobal/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	eng := prog.engine(prog.sites(rules), rules, DefaultOptions())
	res := eng.Run()
	got := map[string]bool{}
	for fn, sum := range eng.summaries {
		if !strings.HasSuffix(fn.ID, "unreadglobal.Write") {
			continue
		}
		for _, o := range sum.Outputs {
			if o.Kind == OutGlobal {
				got[o.Global.Name] = true
			}
		}
	}
	var names []string
	for n := range got {
		names = append(names, n)
	}
	sort.Strings(names)
	// kept: read by a function (shared), exported (Public), its address handed out (taken); dropped: unread
	if len(names) != 3 || !strings.HasSuffix(names[0], "unreadglobal.Public") || !strings.HasSuffix(names[1], "unreadglobal.shared") || !strings.HasSuffix(names[2], "unreadglobal.taken") {
		t.Errorf("globals in the summary of Write = %v, want Public, shared and taken (not unread)", names)
	}
	for _, u := range res.Uncertainties {
		if u.Kind == KindGlobalHoldsNothing {
			t.Errorf("an uncertainty for the dropped variable: %s", u.Detail)
		}
	}
}

// Only the variable that is written and never read is found; the one that Read reads is not.
func TestUnreadGlobalsOfAProgram(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/unreadglobal/...")
	un := unreadGlobals(prog.sg)
	for name := range un {
		if !strings.HasSuffix(name, "unreadglobal.unread") {
			t.Errorf("%s is dropped but some function reads it", name)
		}
	}
	found := false
	for name := range un {
		found = found || strings.HasSuffix(name, "unreadglobal.unread")
	}
	if !found {
		t.Errorf("unreadglobal.unread is not found: %v", un)
	}
}
