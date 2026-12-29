package taint

import (
	"net/url"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The text of a URL keeps what comes from its path and query from the sinks of a destination, and from no other rule
// (testdata/go/cases/urlstring).
// The mark is put only on a text that goes to a sink that hides on it, so no finding that remains carries it: other rules
// see the labels as before.
func TestURLString(t *testing.T) {
	rules := testutil.Layered(t, nil, filepath.Join(testutil.Testdata(), "rules.yaml"),
		filepath.Join(testutil.Testdata(), "rules.rules.yaml"), filepath.Join(testutil.Testdata(), "cases", "urlstring", "redirect.yaml"))
	checkCaseRules(t, "urlstring", rules)
	res, _ := runCaseRules(t, "urlstring", rules)
	for _, f := range res.Findings {
		if slices.ContainsFunc(f.Labels, func(l string) bool { return strings.Contains(l, "url_host_fixed") }) {
			t.Errorf("%s:%d: labels %v", f.Sink.Position.File, f.Sink.Position.Line, f.Labels)
		}
	}
}

// The parts of a URL that String writes are split in two; a field that is in neither would be left out of the text.
func TestURLStringPartsCoverURL(t *testing.T) {
	typ := reflect.TypeFor[url.URL]()
	for i := range typ.NumField() {
		f := typ.Field(i)
		if f.Type.Kind() == reflect.Bool {
			continue
		}
		if slices.Contains(urlHostParts, f.Name) == slices.Contains(urlParts, f.Name) {
			t.Errorf("url.URL.%s is not in exactly one of urlHostParts and urlParts", f.Name)
		}
	}
}
