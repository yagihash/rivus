package goenv

import (
	"os"
	"path/filepath"
	"testing"
)

func TestModFlag(t *testing.T) {
	for name, c := range map[string]struct {
		goLine     string
		modulesTxt bool
		want       string
		content    string // of vendor/modules.txt
	}{
		"vendored":              {"go 1.24\n", true, "-mod=vendor", ""},
		"vendored, oldest":      {"go 1.14\n", true, "-mod=vendor", ""},
		"go line before 1.14":   {"go 1.13\n", true, "-mod=readonly", ""},
		"no go line":            {"", true, "-mod=readonly", ""},
		"no vendor/modules.txt": {"go 1.24\n", false, "-mod=readonly", ""},
		// as "go work vendor" writes it: outside the workspace the go command leaves it aside
		"vendor/ of a workspace":    {"go 1.24\n", true, "-mod=readonly", "## workspace\n# m v0.0.0\n"},
		"workspace among others":    {"go 1.24\n", true, "-mod=readonly", "## other; workspace\r\n"},
		"other annotation":          {"go 1.24\n", true, "-mod=vendor", "## other\n## workspace\n"},
		"module, not an annotation": {"go 1.24\n", true, "-mod=vendor", "# workspace v1.0.0\n"},
	} {
		dir := t.TempDir()
		files := map[string]string{"go.mod": "module m\n\n" + c.goLine}
		if c.modulesTxt {
			files["vendor/modules.txt"] = c.content
		}
		for f, src := range files {
			p := filepath.Join(dir, f)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if got := modFlag(filepath.Join(dir, "go.mod")); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
	if got := modFlag(os.DevNull); got != "-mod=readonly" {
		t.Errorf("no module: %s", got)
	}
}

func TestProxiesOnly(t *testing.T) {
	for in, want := range map[string]string{
		"":                                    "off",
		"direct":                              "off",
		"off":                                 "off",
		"https://proxy.golang.org,direct":     "https://proxy.golang.org",
		"https://a|direct,https://b":          "https://a|https://b",
		"direct,https://a|https://b, direct ": "https://a|https://b",
		"https://a,,off":                      "https://a,off",
	} {
		if got := proxiesOnly(in); got != want {
			t.Errorf("proxiesOnly(%q) = %q, want %q", in, got, want)
		}
	}
}
