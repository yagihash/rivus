package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"testing"
)

// callSites reads the JSONL of `rivus graph calls` and collects the sites of the calls from the caller to the callee.
func callSites(t *testing.T, out []byte, caller, callee string) map[string]bool {
	t.Helper()
	got := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		var l struct {
			Site   string `json:"site"`
			Caller string `json:"caller"`
			Callee *struct {
				ID string `json:"id"`
			} `json:"callee"`
		}
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		if l.Caller == caller && l.Callee != nil && l.Callee.ID == callee {
			got[l.Site] = true
		}
	}
	return got
}
