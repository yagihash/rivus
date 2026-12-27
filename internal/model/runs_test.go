package model

import (
	"strings"
	"testing"
)

// A runs row names a library function that runs its receiver; the row is not a propagator, so the function has no model
// in the sense of HasModel.
func TestRunsReceiverRows(t *testing.T) {
	rs := built(t, "test.yaml", RuleSet{Name: "t@1", Runs: []RunsRow{{Symbol: "dart:core#Iterable.toList", Runs: RunsReceiver}}})
	r := Merge(rs)
	if !r.RunsReceiver("dart:core#Iterable.toList") || r.RunsReceiver("dart:core#Iterable.map") {
		t.Errorf("RunsRecv = %v", r.RunsRecv)
	}
	if r.HasModel("dart:core#Iterable.toList") {
		t.Error("a runs row made a model of the function")
	}
	var none *Rules
	if none.RunsReceiver("dart:core#Iterable.toList") {
		t.Error("no rules run a receiver")
	}
}

func TestRunsRowIsChecked(t *testing.T) {
	for _, c := range []struct{ name, text, want string }{
		{"unknown operand", "runs:\n  - symbol: a#B.c\n    runs: arg0\n", "want receiver"},
		{"no symbol", "runs:\n  - runs: receiver\n", "symbol is required"},
		{"space", "runs:\n  - symbol: \" a#B.c\"\n    runs: receiver\n", "space around"},
	} {
		_, err := parseSet(t, "ruleset: t@1\n"+c.text)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
	}
}

// The rows that name the operand a function asks methods of (the Go standard library) carry at, format and methods;
// each kind takes only its own.
func TestRunsOperandRows(t *testing.T) {
	ok := "ruleset: t@1\nruns:\n" +
		"  - {symbol: fmt.Printf, runs: operands, at: arg1, format: arg0}\n" +
		"  - {symbol: errors.Is, runs: chain, at: arg0, methods: [Is, Unwrap]}\n" +
		"  - {symbol: sort.Sort, runs: methods, at: arg0, methods: [Len, Less, Swap]}\n"
	rs, err := ParseBuiltin(strings.NewReader(ok), "t")
	if err != nil {
		t.Fatal(err)
	}
	if len(rs.Runs) != 3 || rs.Runs[0].Format != "arg0" || len(rs.Runs[2].Methods) != 3 {
		t.Errorf("rows = %+v", rs.Runs)
	}
	for _, c := range []struct{ name, row, want string }{
		{"operands without at", "{symbol: a.B, runs: operands}", "want argN"},
		{"at is not an argument", "{symbol: a.B, runs: operands, at: recv}", "want argN"},
		{"format is not an argument", "{symbol: a.B, runs: operands, at: arg0, format: x}", "want argN"},
		{"operands with methods", "{symbol: a.B, runs: operands, at: arg0, methods: [String]}", "takes no methods"},
		{"chain without methods", "{symbol: a.B, runs: chain, at: arg0}", "needs methods"},
		{"methods with format", "{symbol: a.B, runs: methods, at: arg0, format: arg1, methods: [Len]}", "takes no format"},
		{"receiver with at", "{symbol: a.B, runs: receiver, at: arg0}", "takes no at"},
	} {
		_, err := parseSet(t, "ruleset: t@1\nruns:\n  - "+c.row+"\n")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
	}
}

// The kinds that only the embedded rivus/go/runs set is read for are refused in a rule file, with the row and the reason; the
// kinds that a user's rules do use pass.
func TestRunsBuiltinOnlyKindsAreRefused(t *testing.T) {
	t.Parallel()
	for _, row := range []string{
		"{symbol: fmt.Printf, runs: operands, at: arg1, format: arg0}",
		"{symbol: errors.Is, runs: chain, at: arg0, methods: [Is]}",
		"{symbol: sort.Sort, runs: methods, at: arg0, methods: [Len]}",
	} {
		_, err := parseSet(t, "ruleset: t@1\nruns:\n  - {symbol: a#B.c, runs: receiver}\n  - "+row+"\n")
		if err == nil || !strings.Contains(err.Error(), `runs[1] ("`) || !strings.Contains(err.Error(), "rules that rivus embeds") {
			t.Errorf("%s: err = %v", row, err)
		}
	}
	if _, err := parseSet(t, "ruleset: t@1\nruns:\n  - {symbol: a::T, runs: held_closures, methods: [x]}\n  - {symbol: a#B.c, runs: receiver}\n"); err != nil {
		t.Errorf("rows a user's rules use: %v", err)
	}
}

// An unknown kind is told as such, whatever trait or method the row carries.
func TestRunsUnknownKindBeforeTrait(t *testing.T) {
	t.Parallel()
	_, err := parseSet(t, "ruleset: t@1\nruns:\n  - {symbol: a::f, runs: bogus, trait: T, method: m}\n")
	if err == nil || !strings.Contains(err.Error(), "want receiver") {
		t.Errorf("err = %v", err)
	}
}

// The rows of the Rust kinds are given in the order of the set; no rules have none.
func TestRunsRustRowsAreIndexed(t *testing.T) {
	rs := built(t, "test.yaml", RuleSet{Name: "t@1", Runs: []RunsRow{
		{Symbol: "std::mem::drop", Runs: RunsTypeImpl, Trait: "std::ops::Drop", Method: "drop"},
		{Symbol: "std::ops::FromResidual", Runs: RunsConvertsError, Methods: []string{"from_residual"}, Trait: "std::convert::From", Method: "from"},
		{Symbol: "std::iter::Iterator", Runs: RunsHeldClosures, Methods: []string{"count"}},
		{Symbol: "std::iter::Iterator", Runs: RunsGivenClosures, Methods: []string{"fold"}},
	}})
	if rows := Merge(rs).RunsRustRows(); len(rows) != 4 || rows[0].Symbol != "std::mem::drop" || rows[3].Runs != RunsGivenClosures {
		t.Errorf("rows = %+v", rows)
	}
	var none *Rules
	if len(none.RunsRustRows()) != 0 {
		t.Error("no rules have rows")
	}
}

// The Rust kinds name the impl they ask for and the methods that run them; the built-in model has the rows that graphdb reads.
func TestRunsRustRows(t *testing.T) {
	ok := "ruleset: t@1\nruns:\n" +
		"  - {symbol: std::mem::drop, runs: type_impl, trait: std::ops::Drop, method: drop}\n" +
		"  - {symbol: std::ops::FromResidual, runs: converts_error, methods: [from_residual], trait: std::convert::From, method: from}\n" +
		"  - {symbol: std::iter::Iterator, runs: held_closures, methods: [count]}\n" +
		"  - {symbol: std::iter::Iterator, runs: given_closures, methods: [fold]}\n"
	if _, err := parseSet(t, ok); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, row, want string }{
		{"type_impl without trait", "{symbol: a::f, runs: type_impl, method: m}", "needs trait and method"},
		{"type_impl with methods", "{symbol: a::f, runs: type_impl, trait: T, method: m, methods: [x]}", "takes no methods"},
		{"held_closures without methods", "{symbol: a::T, runs: held_closures}", "needs methods"},
		{"held_closures with trait", "{symbol: a::T, runs: held_closures, methods: [x], trait: T}", "takes no trait or method"},
		{"given_closures with at", "{symbol: a::T, runs: given_closures, methods: [x], at: arg0}", "takes no at or format"},
		{"receiver with method", "{symbol: a#B.c, runs: receiver, method: m}", "takes no trait or method"},
	} {
		_, err := parseSet(t, "ruleset: t@1\nruns:\n  - "+c.row+"\n")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
	}
}

// A path that reads like the name of an embedded set is a file from outside all the same.
func TestPathWithBuiltinPrefixIsNotBuiltin(t *testing.T) {
	t.Parallel()
	for _, text := range []string{
		"ruleset: t@1\norigin: builtin\n",
		"ruleset: t@1\nruns:\n  - {symbol: sort.Sort, runs: methods, at: arg0, methods: [Len]}\n",
	} {
		if _, err := Parse(strings.NewReader(text), "builtin:go-x.yaml"); err == nil {
			t.Errorf("accepted: %q", text)
		}
	}
}
