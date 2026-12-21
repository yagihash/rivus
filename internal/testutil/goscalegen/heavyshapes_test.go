package main

import (
	"os"
	"path/filepath"
	"testing"
)

// testdata/scale-heavy/go/<shape> is what the shape writes at the default size with one function of ballast (-funcs 1 -pkgs 1). It is
// the fixed case of cmd/rivus (TestScaleHeavyGo); the generator and the files must not drift apart. RIVUS_SCALE_UPDATE=1 writes the files.
func TestScaleHeavyFixturesAreTheGeneratorsOutput(t *testing.T) {
	for _, s := range []string{"widemodel", "wrapchain", "stackedwide"} {
		t.Run(s, func(t *testing.T) {
			p := Default()
			p.Funcs, p.Pkgs = 1, 1
			p.Shapes[s] = true
			files, err := Generate(p)
			if err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join("..", "..", "..", "testdata", "scale-heavy", "go", s)
			if os.Getenv("RIVUS_SCALE_UPDATE") == "1" {
				if err := write(dir, files); err != nil {
					t.Fatal(err)
				}
			}
			files[marker] = "written by internal/testutil/goscalegen\n"
			for path, want := range files {
				got, err := os.ReadFile(filepath.Join(dir, path))
				if err != nil {
					t.Fatalf("%s: %v (RIVUS_SCALE_UPDATE=1 writes the fixture)", path, err)
				}
				if string(got) != want {
					t.Errorf("%s differs from what the generator writes (RIVUS_SCALE_UPDATE=1 writes the fixture)", path)
				}
			}
		})
	}
}

// The knobs of the three shapes each grow the code of their own shape and of no other.
func TestHeavyShapesKnobs(t *testing.T) {
	size := func(s string, set func(p *Params)) int {
		p := Default()
		p.Funcs, p.Pkgs = 1, 1
		p.Shapes[s] = true
		set(&p)
		files, err := Generate(p)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for path, src := range files {
			if path != "cmd/main.go" {
				n += len(src)
			}
		}
		return n
	}
	for _, c := range []struct {
		shape, knob string
		set         func(p *Params, n int)
	}{
		{"widemodel", "wfields", func(p *Params, n int) { p.WFields = n }},
		{"widemodel", "wdepth", func(p *Params, n int) { p.WDepth = n }},
		{"widemodel", "wcallers", func(p *Params, n int) { p.WCallers = n }},
		{"wrapchain", "wstages", func(p *Params, n int) { p.WStages = n }},
		{"wrapchain", "whandlers", func(p *Params, n int) { p.WHandlers = n }},
		{"widemodel", "wchain", func(p *Params, n int) { p.WChain = n; p.WCopy = 0 }},
		{"widemodel", "wcopy", func(p *Params, n int) { p.WChain = 16; p.WCopy = n }},
		{"widemodel", "wvalued", func(p *Params, n int) { p.WFields, p.WValued = 32, n }},
		{"stackedwide", "wchain", func(p *Params, n int) { p.WChain = n; p.WCopy = 0 }},
		{"stackedwide", "wcopy", func(p *Params, n int) { p.WChain = 16; p.WCopy = n }},
		{"stackedwide", "wvalued", func(p *Params, n int) { p.WFields, p.WValued = 32, n }},
		{"stackedwide", "shandlers", func(p *Params, n int) { p.SHandlers = n }},
		{"stackedwide", "wstages", func(p *Params, n int) { p.WStages = n }},
		{"stackedwide", "wfields", func(p *Params, n int) { p.WFields = n }},
		{"stackedwide", "wdepth", func(p *Params, n int) { p.WDepth = n }},
	} {
		a := size(c.shape, func(p *Params) { c.set(p, 4) })
		b := size(c.shape, func(p *Params) { c.set(p, 16) })
		if b <= a {
			t.Errorf("%s: -%s 4 -> 16 does not make the code bigger (%d -> %d)", c.shape, c.knob, a, b)
		}
	}
}

// A knob that is too small for a shape is a flag error, not code that does not compile.
func TestHeavySizeError(t *testing.T) {
	p := Default()
	defaultHeavySizes(&p)
	p.Shapes = map[string]bool{"widemodel": true}
	if got := heavySizeError(&p); got != "" {
		t.Fatalf("default: %q", got)
	}
	for name, set := range map[string]func(*Params){
		"-wfields at least 2":          func(p *Params) { p.WFields = 1 },
		"-wdepth at least 1":           func(p *Params) { p.WDepth = 0 },
		"-wvalued at least 1":          func(p *Params) { p.WValued = 0 },
		"-wvalued less than -wfields":  func(p *Params) { p.WValued = p.WFields },
		"-wcopy between 0 and -wchain": func(p *Params) { p.WCopy = p.WChain + 1 },
		"-wstages at least 1":          func(p *Params) { p.Shapes = map[string]bool{"wrapchain": true}; p.WStages = 0 },
	} {
		q := p
		set(&q)
		if got := heavySizeError(&q); got != name {
			t.Errorf("want %q, got %q", name, got)
		}
	}
}
