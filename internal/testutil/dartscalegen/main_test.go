package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testdata/scale-heavy/dart/<shape> is what the shape writes at the default size. It is the fixed case of cmd/rivus
// (TestScaleHeavyDart); the generator and the files must not drift apart. RIVUS_SCALE_UPDATE=1 writes the files.
// .dart_tool/ is in .gitignore, so the test of cmd/rivus writes package_config.json itself and it is not compared here.
func TestScaleHeavyFixturesAreTheGeneratorsOutput(t *testing.T) {
	for _, s := range []string{"widemodel", "wrapchain", "stackedwide"} {
		t.Run(s, func(t *testing.T) {
			p := Default()
			p.Shapes[s] = true
			files, err := Generate(p)
			if err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join("..", "..", "..", "testdata", "scale-heavy", "dart", s)
			if os.Getenv("RIVUS_SCALE_UPDATE") == "1" {
				if err := write(dir, files); err != nil {
					t.Fatal(err)
				}
			}
			for path, want := range files {
				if strings.HasPrefix(path, ".dart_tool") {
					continue
				}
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

func TestDeterministicAndKnobs(t *testing.T) {
	size := func(s string, set func(p *Params)) (int, map[string]string) {
		p := Default()
		p.Shapes[s] = true
		set(&p)
		files, err := Generate(p)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, src := range files {
			n += len(src)
		}
		return n, files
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
		a, fa := size(c.shape, func(p *Params) { c.set(p, 4) })
		a2, fa2 := size(c.shape, func(p *Params) { c.set(p, 4) })
		b, _ := size(c.shape, func(p *Params) { c.set(p, 16) })
		if a != a2 || len(fa) != len(fa2) {
			t.Errorf("%s: two runs wrote different code", c.shape)
		}
		if b <= a {
			t.Errorf("%s: -%s 4 -> 16 does not make the code bigger (%d -> %d)", c.shape, c.knob, a, b)
		}
	}
	if _, err := Generate(Default()); err == nil {
		t.Error("no shape on: no error")
	}
}

// One field is too few: the generated code reads the second one.
func TestWideFieldsAtLeastTwo(t *testing.T) {
	p := Default()
	p.WFields = 1
	if _, err := Generate(p); err == nil {
		t.Error("-wfields 1 was accepted")
	}
}
