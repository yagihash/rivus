package modelfile

import (
	"fmt"
	"strings"
	"testing"
)

// A `*` in a condition that can never meet anything is refused at the line of its item, and the `*` that is read, or
// is part of a type, is taken.
func TestStarInAConditionValue(t *testing.T) {
	// a block list, one item to a line
	file := func(language, when string, cond []string, key string, items []string) []File {
		text := "model: a/b\nlanguage: " + language + "\nentries:\n- function: a.F\n  used_as:\n  - label: sql.statement\n    at: arg1\n    " +
			when + ":\n    - " + strings.Join(cond, "\n      ") + "\n      " + key + ":\n"
		for _, s := range items {
			text += "      - '" + s + "'\n"
		}
		return []File{{Name: "u.yaml", Data: []byte(text)}}
	}
	// bad is the item that is refused, -1 for none
	check := func(name string, files []File, bad int) {
		t.Helper()
		_, err := Load(files)
		if bad < 0 {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			return
		}
		// the line of the item: the one after `values:` or `types:`, and bad more
		data := string(files[0].Data)
		_, items, _ := strings.Cut(data, "s:\n      - '")
		line := strings.Count(data, "\n") - strings.Count(items, "\n") + 1 + bad
		errs, _ := err.(Errors)
		if len(errs) != 1 || errs[0].File != "u.yaml" || errs[0].Line != line || errs[0].Code != CodeValue ||
			strings.Contains(errs[0].Fix, "prefix*") {
			t.Errorf("%s: got %v, want one %s at u.yaml:%d", name, err, CodeValue, line)
		}
	}
	for _, media := range []bool{false, true} {
		cond := []string{"fact: argument_constant_is", "of: arg0"}
		if media {
			cond = append(cond, "media_type: true")
		}
		values := func(items ...string) []File { return file("go", "not_when", cond, "values", items) }
		for _, c := range []struct {
			value string
			taken bool
		}{
			{"*", false}, {"application/*", false}, {"app*json", false}, {"**", false}, {"*a*", false},
			{"*json", true}, {"*+json", true}, {"application/json", true},
		} {
			name := fmt.Sprintf("values %q, media_type %v", c.value, media)
			bad := 0
			if c.taken {
				bad = -1
			}
			check(name, values(c.value), bad)
		}
		check(fmt.Sprintf("the second value, media_type %v", media), values("text/plain", "text/*"), 1)
	}
	for _, language := range []string{"go", "dart", "rust"} {
		types := func(items ...string) []File {
			return file(language, "only_when", []string{"fact: argument_type_is", "of: arg0"}, "types", items)
		}
		for _, s := range []string{"*", "a.T*", "**"} {
			check(language+" "+s, types(s), 0)
		}
		for _, s := range []string{"*a.T", "[]*a.T", "map[string]*a.T", "func(*a.T)", "*const u8", "a.T"} {
			check(language+" "+s, types(s), -1)
		}
		check(language+", the second type", types("a.T", "a.*"), 1)
	}
}
