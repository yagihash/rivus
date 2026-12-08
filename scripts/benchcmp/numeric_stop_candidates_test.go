package main

import (
	"strings"
	"testing"
)

// rivus makes one numeric_stop for each kind of source; the other functions that stop the data of it are in candidates, and the note is
// theirs too. Another kind of uncertainty names its candidates for another reason (the callees of a call): they are not read.
func TestParseResultNumericStopCandidates(t *testing.T) {
	in := `{"findings":[],"uncertainties":[
	  {"kind":"numeric_stop","func":"ex.com/p.a","symbol":"s","position":{"file":"x.go"},"candidates":["ex.com/p.a","ex.com/p.b"]},
	  {"kind":"dynamic_dispatch","func":"ex.com/p.c","symbol":"t","position":{"file":"x.go"},"candidates":["ex.com/p.d"]}]}`
	res, err := ParseResult(strings.NewReader(in), nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, u := range res.Uncertainties {
		got = append(got, u.Func)
	}
	if strings.Join(got, ",") != "a,a,b,c" {
		t.Errorf("functions %q, want a,a,b,c", got)
	}
}
