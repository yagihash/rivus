package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// What a function throws that a row of calls runs on its own (go) or later (defer) does not leave the caller: the caller's
// recover() does not get it, as it does from a function that the row calls there and then.
func TestARowOfGoOrDeferDoesNotThrowInTheCaller(t *testing.T) {
	l := stopModule(t, `import (
	"os"
	"time"
)

func run() {
	defer func() {
		if r := recover(); r != nil {
			_ = os.Remove(r.(string))
		}
	}()
	v := os.Getenv("X")
	time.AfterFunc(0, func() { panic(v) })
}
`)
	for mode, want := range map[string]int{model.CallModeCall: 1, model.CallModeGo: 0, model.CallModeDefer: 0} {
		rules := model.Merge(&model.RuleSet{
			Sources:     []model.Source{{Kind: "call_result", Symbol: "os.Getenv", Labels: []string{"user_input"}}},
			Sinks:       []model.Sink{{Symbol: "os.Remove", Args: []int{0}, Accepts: []string{"user_input"}}},
			Propagators: []model.Propagator{{Symbol: "time.AfterFunc", Calls: []model.CallRow{{Fn: "arg1", Mode: mode}}}},
		})
		e := l.engine(l.sites(rules), rules, DefaultOptions())
		if got := len(e.Run().Findings); got != want {
			t.Errorf("mode %s: %d findings, want %d", mode, got, want)
		}
	}
}
