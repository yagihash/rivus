package modelfile

import (
	"strings"
	"testing"
)

// One case for each key of `facts`, against what a rule file or the table of internal/libfacts says today.
func TestRuleSetOfEachFact(t *testing.T) {
	const set = "ruleset: a/b\n"
	for _, c := range []struct {
		name, language, facts, current string
	}{
		{"runs the receiver", "dart", `{function: "dart:core#Iterable.map", runs: receiver}`,
			`runs: [{symbol: "dart:core#Iterable.map", runs: receiver}]`},
		{"runs operands", "go", "{function: a.Printf, runs: operands, at: arg1, format: arg0}",
			"runs: [{symbol: a.Printf, runs: operands, at: arg1, format: arg0}]"},
		{"runs the chain and methods", "go", "{function: a.Is, runs: chain, at: arg0, methods: [Is]}, {function: a.Sort, runs: methods, at: arg0, methods: [Len, Less]}",
			"runs: [{symbol: a.Is, runs: chain, at: arg0, methods: [Is]}, {symbol: a.Sort, runs: methods, at: arg0, methods: [Len, Less]}]"},
		{"two runs of one Rust function, and a trait", "rust", `{function: "std::iter::Iterator", runs: receiver}, {function: "std::iter::Iterator", runs: given_closures, methods: [fold]}, ` +
			`{function: "std::error::Error", runs: converts_error, trait: "std::convert::From", method: from, methods: [from]}`,
			`runs: [{symbol: "std::iter::Iterator", runs: receiver}, {symbol: "std::iter::Iterator", runs: given_closures, methods: [fold]}, ` +
				`{symbol: "std::error::Error", runs: converts_error, trait: "std::convert::From", method: from, methods: [from]}]`},
		{"role", "dart", `{function: "dart:async#StreamController.new", role: controller_new, sync_arg: sync, order_args: [onListen]}, {function: "dart:async#StreamController.add", role: controller_add}`,
			`roles: [{symbol: "dart:async#StreamController.new", role: controller_new, sync_arg: sync, order_args: [onListen]}, {symbol: "dart:async#StreamController.add", role: controller_add}]`},
		{"reads_config", "go", "{function: a.Get, reads_config: true}", "config_reads: [{symbol: a.Get}]"},
		{"global", "go", "{global: os.Stderr, holds: nothing}, {global: a.Buf, holds: everything}",
			"globals: [{symbol: os.Stderr, holds: nothing}, {symbol: a.Buf, holds: everything}]"},
		// the table has these, so the rule set says nothing of them
		{"facts of the table", "go", `{type: "*os.File", keeps_writes: true}, {type: bytes.Buffer, holds_writes_as_content: true}, ` +
			"{function: fmt.Fprint, operand_methods_to: arg0.content}, {function: errors.Unwrap, operand_methods_to: result, only_operand_methods: true}, {package: fmt, recovers_panics: true}",
			""},
	} {
		t.Run(c.name, func(t *testing.T) {
			file := "model: a/b\nlanguage: " + c.language + "\nfacts: [" + c.facts + "]\nentries: []\n"
			current := set + c.current + "\n"
			if c.language == "rust" {
				current += "self_first: true\n"
			}
			same(t, codeCase{"bundled.yaml", file}, current)
		})
	}
}

func TestRuleSetRefusesAFactThatTheTableDoesNotHave(t *testing.T) {
	for _, c := range []struct{ language, fact, key string }{
		{"go", "{type: a.T, keeps_writes: true}", "keeps_writes"},
		{"go", `{type: "*bytes.Buffer", holds_writes_as_content: true}`, "holds_writes_as_content"},
		{"rust", `{type: "*os.File", keeps_writes: true}`, "keeps_writes"},
		{"go", "{function: a.F, operand_methods_to: result}", "operand_methods_to"},
		{"go", "{function: fmt.Sprint, operand_methods_to: arg0}", "operand_methods_to"},
		{"go", "{function: fmt.Sprint, operand_methods_to: result, only_operand_methods: true}", "operand_methods_to"},
		{"go", "{package: a, recovers_panics: true}", "recovers_panics"},
	} {
		file := "model: a/b\nlanguage: " + c.language + "\nfacts: [" + c.fact + "]\nentries: []\n"
		rs, err := lower(t, codeCase{"bundled.yaml", file}, "bundled.yaml", Options{})
		want := "bundled.yaml:3: E-no-current-form: facts." + c.key + ": "
		if rs != nil || err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%s: RuleSet = %v, %v; want %s...", c.fact, rs, err, want)
		}
	}
}
