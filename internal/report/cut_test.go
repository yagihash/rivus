package report

import (
	"bytes"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/runlimit"
	"github.com/yagihash/rivus/internal/taint"
)

// stopAt is a gate that stops the writing after n findings.
func stopAt(n int, byMemory bool) runlimit.Check {
	asked := 0
	return func() (bool, bool) {
		asked++
		return asked > n, byMemory
	}
}

func findings(n int) []*taint.Finding {
	var out []*taint.Finding
	for i := range n {
		out = append(out, &taint.Finding{ID: "f" + strconv.Itoa(i)})
	}
	return out
}

func TestWriteJSONUntilThatDoesNotStopIsWriteJSON(t *testing.T) {
	for name, v := range writeCases() {
		var want, got bytes.Buffer
		if err := WriteJSON(&want, v); err != nil {
			t.Fatal(err)
		}
		if err := WriteJSONUntil(&got, v, stopAt(1<<30, false), "write"); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Errorf("%s: got:\n%s\nwant:\n%s", name, got.Bytes(), want.Bytes())
		}
	}
}

// A result whose findings are cut is the document of a result that holds only those written and says that it was cut.
func TestWriteJSONUntilCutsTheFindings(t *testing.T) {
	for n := range 3 {
		for _, byMemory := range []bool{false, true} {
			reason := ReasonTimeout
			if byMemory {
				reason = ReasonMemory
			}
			rep := &Report{Findings: findings(3), Uncertainties: []*taint.Uncertainty{}, Summary: Summary{Program: Counts{ByKind: map[string]int{}, ByAttribution: map[string]int{}}}}
			query := &QueryResult{Findings: findings(3)}
			var gotRep, gotQuery bytes.Buffer
			if err := WriteJSONUntil(&gotRep, rep, stopAt(n, byMemory), "write"); err != nil {
				t.Fatal(err)
			}
			if err := WriteJSONUntil(&gotQuery, query, stopAt(n, byMemory), "write"); err != nil {
				t.Fatal(err)
			}
			// the value says it too, and keeps its findings
			if !rep.Summary.Incomplete || !slices.Equal(rep.Summary.IncompleteReasons, []string{reason}) || len(rep.Findings) != 3 || len(rep.Uncertainties) != 1 {
				t.Errorf("report cut after %d: summary %+v, %d findings, %d uncertainties", n, rep.Summary, len(rep.Findings), len(rep.Uncertainties))
			}
			note := strconv.Itoa(3-n) + " of 3 findings were not written into the report"
			if len(rep.Uncertainties) == 1 && (rep.Uncertainties[0].Kind != taint.KindDepthLimit || !strings.Contains(rep.Uncertainties[0].Detail, note)) {
				t.Errorf("report cut after %d: uncertainty %+v", n, rep.Uncertainties[0])
			}
			if !query.Incomplete || !slices.Equal(query.IncompleteReasons, []string{reason}) || len(query.Notes) != 1 || !strings.Contains(query.Notes[0], note) {
				t.Errorf("query cut after %d: %+v", n, query)
			}
			rep.Findings, query.Findings = rep.Findings[:n], query.Findings[:n]
			for _, c := range []struct {
				got  []byte
				want any
			}{{gotRep.Bytes(), rep}, {gotQuery.Bytes(), query}} {
				if want := encoded(t, c.want); !bytes.Equal(c.got, want) || !json.Valid(c.got) {
					t.Errorf("cut after %d: got:\n%s\nwant:\n%s", n, c.got, want)
				}
			}
		}
	}
}
