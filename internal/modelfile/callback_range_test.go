package modelfile

import (
	"fmt"
	"strings"
	"testing"
)

// A range of arguments that is written wrong, or where nothing reads one, is refused with its line.
func TestCallbackArgumentRangeRefused(t *testing.T) {
	const callback = "callbacks: [{function_at: arg0, value_from: [{label: http.request, at: '%s'}]}]"
	const notPosition = "not a position"
	const elsewhere = "read only in callbacks[].value_from[].at"
	rows := []struct{ row, says string }{}
	add := func(format, at, says string) {
		rows = append(rows, struct{ row, says string }{fmt.Sprintf(format, at), says})
	}
	for _, at := range []string{"args...", "recv...", "result...", "varargs...", "named.x...", "arg...", "arg1..", "arg1....", "arg1.Field...", "arg1...Field", "arg1...[]", "arg01..."} {
		add(callback, at, notPosition)
	}
	for _, format := range []string{
		"moves: [{from: '%s', to: result}]",
		"moves: [{from: arg0, to: '%s'}]",
		"used_as: [{label: sql.statement, at: '%s'}]",
		"calls: [{function_at: '%s'}]",
		"calls: [{function_at: arg0, with: ['%s']}]",
		"calls: [{function_at: arg0, with: [arg1], return_to: '%s'}]",
		"value_from: [{label: http.request, at: '%s'}]",
		"moves: [{from: arg0, to: result}]\n  adds_check: [{label: html.escaped, at: '%s'}]",
		"callbacks: [{function_at: '%s', value_from: [{label: http.request, at: arg0}]}]",
	} {
		add(format, "arg1...", elsewhere)
	}
	for _, language := range []string{"go", "rust"} {
		for _, c := range rows {
			row := "entries:\n- function: a.F\n  " + c.row + "\n"
			// the row that is wrong is the last line of the file
			file := "model: a/b\nlanguage: " + language + "\n" + row
			line := fmt.Sprintf("m.yaml:%d:", strings.Count(file, "\n"))
			for who, files := range map[string]codeCase{"user": {"m.yaml", file}, "bundled": {"bundled.yaml", file}} {
				got := loadText(t, files)
				want := line
				if who == "bundled" {
					want = strings.Replace(line, "m.yaml", "bundled.yaml", 1)
				}
				if !strings.Contains(got, string(CodePosition)) || !strings.Contains(got, c.says) ||
					!strings.Contains(got, want) || strings.Count(got, "E-") != 1 {
					t.Errorf("%s %s %q: got %q, want one %s at %s that says %q", language, who, c.row, got, CodePosition, want, c.says)
				}
			}
		}
	}
	// the same in what extend adds
	got := loadText(t, userModel("entries:\n- extend: a.F\n  add:\n    "+fmt.Sprintf(callback, "args...")+"\n"))
	if !strings.Contains(got, string(CodePosition)) || !strings.Contains(got, "m.yaml:6:") || !strings.Contains(got, notPosition) {
		t.Errorf("extend: got %q, want %s at m.yaml:6", got, CodePosition)
	}
}
