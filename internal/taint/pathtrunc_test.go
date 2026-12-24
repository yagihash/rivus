package taint

import "testing"

// pathTruncFree does not count the /cap: steps (the values that closures captured), up to maxCapSegs of them, among the steps
// that it keeps. A /cap: step below the k-th step does not let one more other step stay: the path that is kept has at most
// k steps that count, and cutting it again does not change it.
func TestPathTruncCountsTheCapStepsItKeeps(t *testing.T) {
	const k = 3
	for _, tc := range []struct {
		p, want string
		cut     bool
	}{
		{"/a/b/c", "/a/b/c", false},
		{"/a/b/c/d", "/a/b/c", true},
		// the /cap: steps do not count
		{"/cap:h:0/a/b/c", "/cap:h:0/a/b/c", false},
		{"/cap:h/cap:h:0/a/b/c", "/cap:h/cap:h:0/a/b/c", false},
		{"/a/b/c/cap:h:0", "/a/b/c/cap:h:0", false},
		{"/a/cap:h:0/b/c/d", "/a/cap:h:0/b/c", true},
		// a /cap: step below the k-th step does not keep /d (it did: "/a/b/c/d", of 4 steps that count)
		{"/a/b/c/d/cap:h:0", "/a/b/c", true},
		{"/a/b/c/d/cap:h/cap:h:0", "/a/b/c", true},
		// only maxCapSegs of them do not count: the third one counts as a step
		{"/cap:x/cap:y/cap:z/a/b", "/cap:x/cap:y/cap:z/a/b", false},
		// the "*" and "[]" steps do not count, up to maxElemSegs of them
		{"/files/*/[]/Content", "/files/*/[]/Content", false},
		{"/in/*/[]/a/b", "/in/*/[]/a/b", false},
		{"/in/*/[]/a/b/c", "/in/*/[]/a/b", true},
		{"/*/*/*/*/a/b/c/d", "/*/*/*/*/a/b", true},
		{"/*/*/*/*/*/a/b", "/*/*/*/*/*/a", true},
		{"/cap:h:0/*/[]/a/b/c/d", "/cap:h:0/*/[]/a/b/c", true},
		// more than k+maxCapSegs steps: cut at k, as before
		{"/cap:h/cap:h:0/a/b/c/d", "/cap:h/cap:h:0/a", true},
	} {
		got, cut := pathTruncFree(tc.p, k, maxElemSegs)
		if got != tc.want || cut != tc.cut {
			t.Errorf("pathTruncFree(%q, %d) = %q, %v; want %q, %v", tc.p, k, got, cut, tc.want, tc.cut)
		}
		if again, cut2 := pathTruncFree(got, k, maxElemSegs); again != got || cut2 {
			t.Errorf("pathTruncFree(%q, %d) = %q, %v: cutting %q again changes it", got, k, again, cut2, got)
		}
	}
}

// With no allowance (Dart and Rust: freeElemSegs) the "*" and "[]" steps count as the other steps do.
func TestPathTruncFreeWithoutAllowance(t *testing.T) {
	got, cut := pathTruncFree("/files/*/[]/Content", 3, 0)
	if got != "/files/*/[]" || !cut {
		t.Errorf("pathTruncFree = %q, %v; want %q, true", got, cut, "/files/*/[]")
	}
}

// At depth 0 nothing is free (a coarsened function, -dep-k 0).
func TestPathTruncDepthZeroCutsElemSteps(t *testing.T) {
	if got, cut := pathTruncFree("/*/[]/*", 0, maxElemSegs); got != "" || !cut {
		t.Errorf("pathTruncFree = %q, %v; want \"\", true", got, cut)
	}
}

// The /cap: steps are free under the condition they have without "*" and "[]": the path without the free steps is within
// k+maxCapSegs. Else the path is cut at k as before.
func TestPathTruncCapStepsOfAPathWithElemSteps(t *testing.T) {
	for _, tc := range []struct {
		p, want string
		k       int
	}{
		{"/cap:a/cap:b/x/y/z/w", "/cap:a", 1},
		{"/cap:a/cap:b/*/x/y/z/w", "/cap:a", 1},
		{"/cap:a/cap:b/*/x/y", "/cap:a/cap:b/*/x/y", 2},
	} {
		if got, _ := pathTruncFree(tc.p, tc.k, maxElemSegs); got != tc.want {
			t.Errorf("pathTruncFree(%q, %d) = %q, want %q", tc.p, tc.k, got, tc.want)
		}
	}
}

// A whole cell that holds the element of a container, read through the container's own `[]` step, is the element's path with the
// read below it (elemHeld); anything else is left to the plain join.
func TestElemHeld(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ p, rest, want string }{
		{"/[]/*", "/[]/topic", "/[]/*/topic"},   // the elements of a stream: the object is below no `*` of the read
		{"/[]/*", "/[]/*/topic", "/[]/*/topic"}, // the elements of a list, which the read follows with a `*`
		{"/[]/*", "/[]/*", "/[]/*"},             // the object itself
		{"/[]", "/[]/x", "/[]/x"},               // the element, not a pointer
		{"/[]/*", "/[]", "/[]/*"},               // the element step only
		{"/[]/*", "/[]x/y", ""},                 // not a `[]` step
		{"/[]/*", "/topic", ""},                 // the read is not through an element
		{"/f", "/[]/topic", ""},                 // the held path is not an element
		{"", "/[]/topic", ""},                   // the whole parameter
		{"/[]/*/f", "/[]/topic", ""},            // an element's field
		// the element is a container too (a list of lists): the inner list's own `[]` and `*` steps stay, once each
		{"/[]/*", "/[]/*/[]/*/topic", "/[]/*/[]/*/topic"},
		{"/[]/*", "/[]/*/[]/topic", "/[]/*/[]/topic"},
		{"/[]/*/[]/*", "/[]/*/[]/topic", "/[]/*/[]/*/[]/topic"}, // the inner list held in a list of lists: its own `[]` stays
	} {
		got, ok := elemHeld(tc.p, tc.rest)
		if (tc.want != "") != ok || got != tc.want {
			t.Errorf("elemHeld(%q, %q) = %q, %v; want %q", tc.p, tc.rest, got, ok, tc.want)
		}
	}
}
