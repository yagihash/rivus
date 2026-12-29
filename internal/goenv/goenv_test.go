package goenv

import "testing"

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
