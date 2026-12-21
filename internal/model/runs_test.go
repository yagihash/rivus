package model

import (
	"strings"
	"testing"
)

// A runs row names a library function that runs its receiver; the row is not a propagator, so the function has no model
// in the sense of HasModel.
func TestRunsReceiverRows(t *testing.T) {
	rs, err := parseSet(t, "ruleset: t@1\nruns:\n  - symbol: dart:core#Iterable.toList\n    runs: receiver\n")
	if err != nil {
		t.Fatal(err)
	}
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
	rs, err := parseSet(t, ok)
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
