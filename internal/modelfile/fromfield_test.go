package modelfile

import "testing"

// The source of a move takes fields of recv or argN and no other step with them.
func TestParsePositionFromField(t *testing.T) {
	for s, want := range map[string]Code{
		"arg0.URL":         "",
		"recv.cfg.addr":    "",
		`arg0."value"`:     "",
		"args.URL":         CodePositionUnimplemented,
		"result.URL":       CodePositionUnimplemented,
		"arg0.URL[]":       CodePositionUnimplemented,
		"arg0[].URL":       CodePositionUnimplemented,
		"arg0.URL.value":   CodePositionUnimplemented,
		"arg0.content.URL": CodePositionUnimplemented,
		"named.x.URL":      CodePositionUnimplemented,
	} {
		if _, code, why := parsePosition(s, slotFrom); code != want {
			t.Errorf("%s: code %q (%s), want %q", s, code, why, want)
		}
	}
}
