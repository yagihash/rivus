package main

import (
	"strings"
	"testing"
)

func TestRustRules(t *testing.T) {
	l, ok := registry["rust"]
	if !ok {
		t.Fatal("rust is not registered")
	}
	rules, err := l.Rules("", "expressions-if-expr-ifexpression--let-chain")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"model: migrated/scripts/benchcmp/rules.rust", `function: expressions_if_expr_ifexpression__let_chain::rt::source`, `function: expressions_if_expr_ifexpression__let_chain::rt::sink`} {
		if !strings.Contains(rules, want) {
			t.Errorf("rules lack %q:\n%s", want, rules)
		}
	}
	args := strings.Join(l.Args("/b", "assert"), " ")
	if !strings.Contains(args, "-lang rust") || !strings.Contains(args, "-C /b/fixtures/rust/assert") {
		t.Errorf("args: %s", args)
	}
}
