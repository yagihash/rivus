package taint

import (
	"strings"
	"testing"
)

// The cut names are read without splitting the path: the same answers as the plain version that splits it.
func TestCutNameWithoutSplit(t *testing.T) {
	segs := []string{"a", "b_1", "*", "[]", "[k]", "cap:x1:0", "cap:x2:3", "cap:y", "", "$f"}
	refName := func(full, kept string) string {
		if len(full) <= len(kept) {
			return ""
		}
		parts := strings.Split(full[len(kept):], "/")
		for i := len(parts) - 1; i >= 0; i-- {
			if isFieldSeg(parts[i]) {
				return parts[i]
			}
		}
		return ""
	}
	refCap := func(full, kept string) string {
		if len(full) <= len(kept) {
			return ""
		}
		var caps []string
		add := func(seg string) {
			if strings.HasPrefix(seg, "cap:") {
				if j := strings.LastIndex(seg, ":"); j > len("cap:") {
					caps = append(caps, seg[:j])
				}
			}
		}
		for _, seg := range strings.Split(full[len(kept):], "/") {
			add(seg)
		}
		if len(caps) == 0 {
			ks := strings.Split(kept, "/")
			for i := len(ks) - 1; i >= 0 && len(caps) == 0; i-- {
				add(ks[i])
			}
		}
		if len(caps) != 1 {
			return ""
		}
		return caps[0]
	}
	var paths []string
	var gen func(prefix string, n int)
	gen = func(prefix string, n int) {
		paths = append(paths, prefix)
		if n == 0 {
			return
		}
		for _, s := range segs {
			gen(prefix+"/"+s, n-1)
		}
	}
	gen("", 4)
	for _, full := range paths {
		for i := 0; i <= len(full); i++ {
			if i < len(full) && full[i] != '/' && i != 0 {
				continue
			}
			kept := full[:i]
			if got, want := cutName(full, kept), refName(full, kept); got != want {
				t.Fatalf("cutName(%q, %q) = %q, want %q", full, kept, got, want)
			}
			if got, want := closureOfCut(full, kept), refCap(full, kept); got != want {
				t.Fatalf("closureOfCut(%q, %q) = %q, want %q", full, kept, got, want)
			}
		}
	}
}
