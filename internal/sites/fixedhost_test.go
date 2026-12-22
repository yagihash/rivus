package sites

import "testing"

func TestFixesHost(t *testing.T) {
	t.Parallel()
	for s, want := range map[string]bool{
		"https://api.example.com/":      true,
		"HTTP://h?q=":                   true,
		"wss://h:443/ws":                true,
		"ws://h#":                       true,
		"https://u:p@h/":                true,
		"https://[::1]:8080/":           true,
		"https://api.example.com":       false, // the value may go on with .evil.com or @evil.com
		"https://api.example.com:":      false,
		"https://":                      false,
		"https:///":                     false,
		"https://user@/":                false,
		"https://:443/":                 false,
		"https://api.example.com\\@e/":  false,
		"https://api.example.com \t/":   false,
		"//api.example.com/":            false,
		"/users/":                       false,
		"api.example.com/":              false,
		"ftp://h/":                      false,
		"dns://resolver/":               false,
		"javascript://h/":               false,
		" https://api.example.com/":     false,
		"go to https://api.example.com": false,
	} {
		if got := fixesHost(s); got != want {
			t.Errorf("fixesHost(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestFormatPrefix(t *testing.T) {
	t.Parallel()
	for f, want := range map[string]string{
		"https://h/%s":  "https://h/",
		"https://h%s/":  "https://h",
		"a%%20b/%d/x":   "a%20b/",
		"%s://h/":       "",
		"no verb":       "no verb",
		"trailing %%":   "trailing %",
		"incomplete %":  "incomplete ",
		"https://h:%d/": "https://h:",
	} {
		if got := formatPrefix(f); got != want {
			t.Errorf("formatPrefix(%q) = %q, want %q", f, got, want)
		}
	}
}
