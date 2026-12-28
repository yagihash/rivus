package packs

import (
	"io/fs"
	"os"
	"slices"
	"testing"

	"go.yaml.in/yaml/v4"
)

// The Content-Types that take an xss sink away are written once for each sink, in the built-in models and in the packs.
// Every copy says the same list; a type that a browser can run as HTML or as a script is in none. text/css is one of them,
// and beside each copy stands a use of css.response_body that takes exactly the rest of the list: a call where every
// type that can apply is safe and not every one is safe without text/css. Where the condition reads one constant, that is
// only_when text/css; where it reads several types, only_when of the whole list and not_when of the list without text/css,
// so that no call loses both findings.
func TestSafeContentTypesAreTheSameInEveryCopy(t *testing.T) {
	want := []string{
		"application/json", "*+json", "text/plain", "text/css", "text/csv", "application/octet-stream",
		"image/png", "image/jpeg", "image/gif", "image/webp", "image/avif", "image/bmp", "image/x-icon", "image/vnd.microsoft.icon",
		"audio/mpeg", "audio/mp4", "audio/aac", "audio/ogg", "audio/wav", "audio/webm", "audio/flac",
		"video/mp4", "video/webm", "video/ogg", "video/mpeg", "video/mp2t", "video/quicktime",
		"audio/mpegurl", "audio/x-mpegurl", "application/vnd.apple.mpegurl", "application/x-mpegurl",
		"application/pdf",
	}
	css := []string{"text/css"}
	rest := slices.DeleteFunc(slices.Clone(want), func(v string) bool { return v == "text/css" })
	copies := map[string]int{}
	for _, dir := range []string{"models", "../model/builtin/models"} {
		fsys := os.DirFS(dir)
		names, err := fs.Glob(fsys, "*.yaml")
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			b, err := fs.ReadFile(fsys, name)
			if err != nil {
				t.Fatal(err)
			}
			var doc any
			if err := yaml.Unmarshal(b, &doc); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			xss, styles := 0, 0
			var walk func(any)
			walk = func(v any) {
				switch v := v.(type) {
				case []any:
					for _, e := range v {
						walk(e)
					}
				case map[string]any:
					only, not := contentTypes(v["only_when"]), contentTypes(v["not_when"])
					switch {
					case only.values == nil && not.values == nil:
					case v["label"] == "html.response_body":
						if only.values != nil || !slices.Equal(not.values, want) {
							t.Errorf("%s: html.response_body: only_when %q, not_when %q, want not_when %q", name, only.values, not.values, want)
						}
						xss++
					case v["label"] == "css.response_body" && only.fact == "argument_constant_is":
						if !slices.Equal(only.values, css) || not.values != nil {
							t.Errorf("%s: css.response_body: only_when %q, not_when %q, want only_when %q", name, only.values, not.values, css)
						}
						styles++
					case v["label"] == "css.response_body":
						if !slices.Equal(only.values, want) || !slices.Equal(not.values, rest) {
							t.Errorf("%s: css.response_body: only_when %q, not_when %q, want %q and %q", name, only.values, not.values, want, rest)
						}
						styles++
					default:
						t.Errorf("%s: a list of Content-Types on a use of %v", name, v["label"])
					}
					for _, e := range v {
						walk(e)
					}
				}
			}
			walk(doc)
			if xss != styles {
				t.Errorf("%s: %d uses of html.response_body with a list, %d of css.response_body", name, xss, styles)
			}
			copies[name] = xss
		}
	}
	// a file that is no longer read would pass in silence
	for _, name := range []string{"go-net-http.yaml", "go-echo.yaml", "go-gin.yaml", "dart-shelf.yaml", "dart-dart_frog.yaml"} {
		if copies[name] == 0 {
			t.Errorf("%s: no list of safe Content-Types was read", name)
		}
	}
}

type typeList struct {
	fact   string
	values []string
}

// contentTypes is the list of media types of the conditions of a use, the zero value where none has one.
func contentTypes(conditions any) typeList {
	var out typeList
	list, _ := conditions.([]any)
	for _, c := range list {
		c, _ := c.(map[string]any)
		if c["media_type"] != true {
			continue
		}
		out.fact, _ = c["fact"].(string)
		values, _ := c["values"].([]any)
		for _, v := range values {
			s, _ := v.(string)
			out.values = append(out.values, s)
		}
	}
	return out
}
