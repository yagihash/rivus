package packs

import (
	"io/fs"
	"os"
	"slices"
	"testing"

	"go.yaml.in/yaml/v4"
)

// The Content-Types that take an xss sink away are written once for each sink, in the built-in models and in the packs.
// Every copy says the same list; a type that a browser can run as HTML or as a script is in none.
func TestSafeContentTypesAreTheSameInEveryCopy(t *testing.T) {
	want := []string{
		"application/json", "*+json", "text/plain", "text/csv", "application/octet-stream",
		"image/png", "image/jpeg", "image/gif", "image/webp", "image/avif", "image/bmp", "image/x-icon", "image/vnd.microsoft.icon",
		"audio/mpeg", "audio/mp4", "audio/aac", "audio/ogg", "audio/wav", "audio/webm", "audio/flac",
		"video/mp4", "video/webm", "video/ogg", "video/mpeg", "video/mp2t", "video/quicktime",
		"audio/mpegurl", "audio/x-mpegurl", "application/vnd.apple.mpegurl", "application/x-mpegurl",
		"application/pdf",
	}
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
			var walk func(any)
			walk = func(v any) {
				switch v := v.(type) {
				case []any:
					for _, e := range v {
						walk(e)
					}
				case map[string]any:
					if v["media_type"] == true {
						var got []string
						values, _ := v["values"].([]any)
						for _, e := range values {
							s, _ := e.(string)
							got = append(got, s)
						}
						if !slices.Equal(got, want) {
							t.Errorf("%s: %v: values = %q, want %q", name, v["fact"], got, want)
						}
						copies[name]++
					}
					for _, e := range v {
						walk(e)
					}
				}
			}
			walk(doc)
		}
	}
	// a file that is no longer read would pass in silence
	for _, name := range []string{"go-net-http.yaml", "go-echo.yaml", "go-gin.yaml", "dart-shelf.yaml", "dart-dart_frog.yaml"} {
		if copies[name] == 0 {
			t.Errorf("%s: no list of safe Content-Types was read", name)
		}
	}
}
