package main

import "testing"

func TestFlowFlags(t *testing.T) {
	defer func() { defaultFlags = false }()
	defaultFlags = false
	if got := flowFlags(); len(got) != len(rivusFlags) {
		t.Fatalf("numeric flags = %v, want %v", got, rivusFlags)
	}
	defaultFlags = true
	for _, f := range flowFlags() {
		if f == "-numeric-taint" {
			t.Fatalf("default flags hold -numeric-taint: %v", flowFlags())
		}
	}
	if len(flowFlags()) != len(rivusFlags)-1 {
		t.Fatalf("default flags = %v", flowFlags())
	}
}

func TestStringRowsOnly(t *testing.T) {
	rows := []Row{{Type: "int"}, {Type: "string"}, {Type: "string"}}
	got, err := stringRowsOnly(rows)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %d rows, err %v", len(got), err)
	}
	if _, err := stringRowsOnly(rows[:1]); err == nil {
		t.Fatal("no string row must be an error")
	}
}
