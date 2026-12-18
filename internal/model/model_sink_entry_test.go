package model

import (
	"strings"
	"testing"
)

func TestArgEntryCondValues(t *testing.T) {
	t.Parallel()
	c := &ArgEntryCond{Key: "content-type", IgnoreCase: true, MediaType: true,
		Values: []string{"application/json", "*+json", "text/plain"}}
	for v, want := range map[string]bool{
		"application/json":                true,
		"Application/JSON; charset=utf-8": true,
		" text/plain ;charset=x":          true,
		"application/problem+json":        true,
		"+json":                           false, // the suffix alone is not a type
		"text/html":                       false,
		"text/html; charset=utf-8":        false,
		"application/json-seq":            false,
		"":                                false,
	} {
		if got := c.ValueMatches(v); got != want {
			t.Errorf("ValueMatches(%q) = %v, want %v", v, got, want)
		}
	}
	if !c.KeyMatches("Content-Type") || c.KeyMatches("Content-Length") {
		t.Error("the key is compared without regard to case, and only that key")
	}
	if (&ArgEntryCond{Key: "k"}).KeyMatches("K") {
		t.Error("without ignore_case the key is compared as it is")
	}
}

func TestUnlessArgEntryIsChecked(t *testing.T) {
	t.Parallel()
	const head = "ruleset: t@1\nsinks:\n  - symbol: package:x/a.dart#f\n    category: xss\n    unless_arg_entry: "
	for name, tc := range map[string]struct{ cond, wantErr string }{
		"ok":            {"{named: headers, key: content-type, values: [text/plain]}", ""},
		"by position":   {"{arg: 1, key: content-type, values: [text/plain]}", ""},
		"no argument":   {"{key: content-type, values: [text/plain]}", "by arg"},
		"both":          {"{arg: 1, named: h, key: k, values: [v]}", "by arg"},
		"no key":        {"{named: h, values: [v]}", "needs key"},
		"no values":     {"{named: h, key: k}", "needs values"},
		"bare star":     {"{named: h, key: k, values: ['*']}", "matches nothing"},
		"upper media":   {"{named: h, key: k, media_type: true, values: [Text/Plain]}", "lower case"},
		"unknown field": {"{named: h, key: k, values: [v], keys: [x]}", "keys"},
	} {
		_, err := Parse(strings.NewReader(head+tc.cond+"\n"), "t.yaml")
		switch {
		case tc.wantErr == "" && err != nil:
			t.Errorf("%s: %v", name, err)
		case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
			t.Errorf("%s: error %v, want one with %q", name, err, tc.wantErr)
		}
	}
}
