package main

import (
	"strings"
	"testing"
)

// A limit of the shape for one count wins over max_ratio; a count without one has max_ratio.
func TestLimitsOfAShape(t *testing.T) {
	s := &Shape{Name: "x", Gate: []string{"a", "b"}, MaxRatio: 2.5, Limits: map[string]float64{"b": 1.3}}
	runs := []Run{
		{N: 10, Work: map[string]int64{"a": 100, "b": 100}},
		{N: 20, Work: map[string]int64{"a": 240, "b": 140}}, // a: 2.4 passes 2.5; b: 1.4 fails 1.3
		{N: 40, Work: map[string]int64{"a": 480, "b": 182}}, // b: 1.3 is exactly the limit
	}
	f := failures("x", ratios(s, runs))
	if len(f) != 1 || !strings.Contains(f[0], "x: b N=10→20: 100 → 140, ratio 1.400 > limit 1.30") {
		t.Errorf("failures: %q", f)
	}
}

// A count that grows by the square fails a count with a limit of the linear kind.
func TestSquareFailsTheNewCounts(t *testing.T) {
	s := &Shape{Name: "q", Gate: []string{"summary_elems", "summary_steps"}, MaxRatio: 2.5, Limits: map[string]float64{"summary_elems": 2.3, "summary_steps": 2.3}}
	runs := []Run{
		{N: 10, Work: map[string]int64{"summary_elems": 100, "summary_steps": 1000}},
		{N: 20, Work: map[string]int64{"summary_elems": 200, "summary_steps": 4000}},
		{N: 40, Work: map[string]int64{"summary_elems": 400, "summary_steps": 16000}},
	}
	f := failures("q", ratios(s, runs))
	if len(f) != 2 || !strings.Contains(f[0], "summary_steps") {
		t.Errorf("failures: %q", f)
	}
}

func TestLimitsConfig(t *testing.T) {
	for name, in := range map[string]string{
		"not gated":    `{"shapes":[{"name":"a","gen_shapes":"scc","param":"ring","base":10,"gate":["x"],"max_ratio":2,"limits":{"y":1.3}}]}`,
		"not positive": `{"shapes":[{"name":"a","gen_shapes":"scc","param":"ring","base":10,"gate":["x"],"max_ratio":2,"limits":{"x":0}}]}`,
		"in defaults":  `{"defaults":{"limits":{"x":1.3}},"shapes":[{"name":"a","gen_shapes":"scc","param":"ring","base":10,"steps":3,"gate":["x"],"max_ratio":2}]}`,
	} {
		if _, err := loadConfig(writeConfig(t, in)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// The shipped configuration gates the new counts of every shape, with a limit of its own for each.
func TestShippedLimits(t *testing.T) {
	c, err := loadConfig("shapes.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range c.Shapes {
		for _, m := range []string{"summary_elems", "summary_steps"} {
			if !contains(s.Gate, m) {
				t.Errorf("%s does not gate %s", s.Name, m)
			}
		}
		for _, m := range s.Gate {
			if _, ok := s.Limits[m]; !ok {
				t.Errorf("%s: no limit of its own for %s", s.Name, m)
			}
		}
	}
}
