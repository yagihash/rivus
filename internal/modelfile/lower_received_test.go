package modelfile

import (
	"strings"
	"testing"
)

const requestRow = "entries:\n- type: \"*net/http.Request\"\n  value_from:\n  - "

// empty_when_received makes its rule, in a file of the user's and in a bundled one.
func TestRuleSetOfEmptyWhenReceived(t *testing.T) {
	body := requestRow + "{label: http.request, as: parameter, empty_when_received: [URL.Host, Host]}\n"
	for name, file := range map[string]codeCase{"user": userModel(body), "bundled": bundledModel(body)} {
		t.Run(name, func(t *testing.T) { same(t, file) })
	}
}

// An extend does not take the key: it adds rules beside the row's, and a source keeps a field empty only where every
// rule that gives the label says so.
func TestLoadRefusesEmptyWhenReceivedOfExtend(t *testing.T) {
	_, _, err := layer(t, userModel("entries:\n- extend: \"*net/http.Request\"\n  add:\n    value_from: [{label: http.request, as: parameter, empty_when_received: [URL.Host]}]\n"), Options{})
	errs, ok := err.(Errors)
	if !ok || len(errs) == 0 || errs[0].Code != CodeUnknownField || errs[0].Line == 0 || !strings.Contains(errs[0].Error(), "empty_when_received") {
		t.Errorf("got %v, want E-unknown-field on empty_when_received with a line", err)
	}
}

// Where the key would do nothing it is refused, with its line.
func TestLoadRefusesEmptyWhenReceived(t *testing.T) {
	const item = requestRow + "{label: http.request, "
	const key = "empty_when_received"
	for _, tc := range []struct {
		body string
		code Code
	}{
		{item + "as: subtype_parameter, " + withCall + ", " + key + ": [URL.Host]}\n", CodeKeyConflict},
		{item + "as: parameter, " + key + ": []}\n", CodeEmptyList},
		{item + "as: parameter, " + key + ": URL.Host}\n", CodeValue},
		{item + "as: parameter, " + key + ": [\"URL..Host\"]}\n", CodeValue},
		{item + "as: parameter, " + key + ": [\"URL.[]\"]}\n", CodeValue},
		{"entries:\n- function: a.F\n  value_from: [{label: http.request, at: result0, " + key + ": [URL.Host]}]\n", CodeUnknownField},
		{"entries:\n- field: a.T.F\n  value_from: [{label: http.request, " + key + ": [URL.Host]}]\n", CodeUnknownField},
	} {
		for name, file := range map[string]codeCase{"user": userModel(tc.body), "bundled": bundledModel(tc.body)} {
			_, _, err := layer(t, file, Options{})
			errs, ok := err.(Errors)
			if !ok || len(errs) == 0 {
				t.Errorf("%s: %q: got %v, want an error", name, tc.body, err)
				continue
			}
			if e := errs[0]; e.Code != tc.code || e.Line == 0 || !strings.Contains(e.Error(), key) && !strings.Contains(e.Error(), "value_from") {
				t.Errorf("%s: %q: got %s %v, want %s with a line", name, tc.body, e.Code, e, tc.code)
			}
		}
	}
}

// The key is for Go: Dart and Rust refuse it.
func TestLoadRefusesEmptyWhenReceivedOutsideGo(t *testing.T) {
	for _, lang := range []string{"dart", "rust"} {
		doc := "model: a/b\nlanguage: " + lang + "\n" + requestRow + "{label: http.request, as: parameter, empty_when_received: [URL.Host]}\n"
		_, _, err := layer(t, codeCase{"m.yaml", doc}, Options{})
		errs, _ := err.(Errors)
		if len(errs) == 0 || errs[0].Code != CodeKeyConflict || errs[0].Line == 0 || !strings.Contains(errs[0].Error(), "Go only") {
			t.Errorf("%s: got %v", lang, err)
		}
	}
}
