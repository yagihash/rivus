package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A part of a text (`k[1:]`) is not the text: compared or used as a key, it is not read as the constant the whole is, which
// would leave out the branch or the cell that holds the flow.
func TestPartOfATextIsNotTheWholeConstant(t *testing.T) {
	const head = `package zz

import "os"

const pre = "/api/"

type conf struct{ mode string }

func sink(s string) {}
func by(k, v string) {
	if k == "alpha" {
		sink(v)
	}
}
func route(p, v string) {
	switch p {
	case "user":
		sink(v)
	}
}
func cut(k, v string)   { by(k[1:], v) }
func pass(k, v string)  { by(k, v) }
func named[S ~string](k S, v string) { by(string(k[1:]), v) }
func run(c *conf, v string) {
	if c.mode == "alpha" {
		sink(v)
	}
}

func main() {
	v := os.Getenv("X")
	k := "xalpha"
	_ = k
`
	rules := emptyRules()
	rules.CallSources = map[string][]model.Source{"os.Getenv": {{Kind: "call_result", Symbol: "os.Getenv", Labels: []string{"user_input"}}}}
	rules.Sinks["zz.sink"] = []model.Sink{{Symbol: "zz.sink", Args: []int{0}}}
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		// the whole constant decides the branch: what the cases below must not do with a part of it
		{"whole", `by(k, v)`, 0},
		{"whole field", `run(&conf{mode: k}, v)`, 0},
		{"branch", `by(k[1:], v)`, 1},
		{"switch on a constant prefix", `p := "/api/user"; route(p[len(pre):], v)`, 1},
		{"two functions, cut first", `pass(k[1:], v)`, 1},
		{"two functions, cut inside", `cut(k, v)`, 1},
		{"type parameter", `named(k, v)`, 1},
		{"part of bytes", `b := []byte(k); by(string(b[1:]), v)`, 1},
		{"map read", `m := map[string]string{"alpha": v, "b": ""}; sink(m[k[1:]])`, 1},
		{"map write", `m := map[string]string{}; m[k[1:]] = v; sink(m["alpha"])`, 1},
		{"field", `run(&conf{mode: k[1:]}, v)`, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := runGo(t, head+"\t"+tc.body+"\n}\n", rules, nil, 1)
			if got := len(res.Findings); got != tc.want {
				t.Errorf("%s: %d findings, want %d", tc.body, got, tc.want)
			}
		})
	}
}
