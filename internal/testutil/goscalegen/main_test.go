package main

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"testing"
)

func digest(files map[string]string) string {
	var paths []string
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	h := sha256.New()
	for _, p := range paths {
		h.Write([]byte(p + "\x00" + files[p] + "\x00"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// The same parameters write the same code, every time, for every shape alone and for all of them.
func TestDeterministic(t *testing.T) {
	sets := [][]string{{}, allShapes}
	for _, s := range append(append([]string{}, allShapes...), namedShapes...) {
		sets = append(sets, []string{s})
	}
	for _, set := range sets {
		mk := func() map[string]string {
			p := Default()
			p.Funcs = 200
			for _, s := range set {
				p.Shapes[s] = true
			}
			files, err := Generate(p)
			if err != nil {
				t.Fatalf("%v: %v", set, err)
			}
			return files
		}
		//lint:ignore SA4000 the test is that the same call twice gives the same answer
		if digest(mk()) != digest(mk()) {
			t.Errorf("shapes %v: two runs wrote different code", set)
		}
	}
}

// "all" does not switch on the shapes of the scale watch, and its output is the one from before they were added
// (the digests were taken from the generator without them).
func TestAllUnchanged(t *testing.T) {
	gen := func(shapes []string) map[string]string {
		p := Default()
		for _, s := range shapes {
			p.Shapes[s] = true
		}
		files, err := Generate(p)
		if err != nil {
			t.Fatal(err)
		}
		return files
	}
	if got, want := digest(gen(allShapes)), "77b07adf6ad7d8c3bc5c96e1b535b2b4d4362906df40334ecd5a4339fd79b6cf"; got != want {
		t.Errorf("digest of all = %s, want %s", got, want)
	}
	if got, want := digest(gen(nil)), "85f1e884ae585876e49805c3bb411c05e69863b2d64ed50c7e70a967ea761d03"; got != want {
		t.Errorf("digest of the ballast = %s, want %s", got, want)
	}
}

func scaleBytes(t *testing.T, s scaleShape, n int) int {
	p := Default()
	p.Funcs, p.Pkgs = 20, 2
	p.Shapes[s.name] = true
	*s.size(&p) = n
	files, err := Generate(p)
	if err != nil {
		t.Fatalf("%s: %v", s.name, err)
	}
	total := 0
	for path, src := range files {
		if len(path) > len(s.pkg) && path[:len(s.pkg)+1] == s.pkg+"/" {
			total += len(src)
		}
	}
	if total == 0 {
		t.Fatalf("%s: no file in %s/", s.name, s.pkg)
	}
	return total
}

// Twice the size writes about twice the code (the shapes of the watch), except quadratic: about four times.
func TestScaleShapesGrow(t *testing.T) {
	for _, s := range scaleShapes {
		a, b := scaleBytes(t, s, 100), scaleBytes(t, s, 200)
		ratio := float64(b) / float64(a)
		lo, hi := 1.8, 2.2
		if s.name == "quadratic" {
			lo, hi = 3.5, 4.5
		}
		if ratio < lo || ratio > hi {
			t.Errorf("%s: size 100 -> 200 grows the code by %.2f, want %.1f..%.1f", s.name, ratio, lo, hi)
		}
	}
}

// Every shape is listed once: scaleShapes has no repeat, namedShapes is the shapes that "all" does not turn on plus
// those of scaleShapes, and the visitor shape is chosen by name like the others.
func TestShapeRegistrationOnce(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range append(append([]string{}, allShapes...), namedShapes...) {
		if seen[s] {
			t.Errorf("shape %q is listed twice", s)
		}
		seen[s] = true
	}
	names := map[string]bool{}
	for _, s := range scaleShapes {
		if names[s.name] {
			t.Errorf("scale shape %q is registered twice", s.name)
		}
		names[s.name] = true
		if !seen[s.name] {
			t.Errorf("scale shape %q is not in the shape names", s.name)
		}
	}
	if !names["visitor"] {
		t.Fatal("visitor is not a scale shape")
	}
	p := Default()
	p.Funcs, p.Pkgs = 20, 2
	p.Shapes["visitor"] = true
	files, err := Generate(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := files["vis/vis.go"]; !ok {
		t.Error("-shapes visitor wrote no vis/vis.go")
	}
}
