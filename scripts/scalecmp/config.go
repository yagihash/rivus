package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Shape is one row of the configuration: a shape of goscalegen and the parameter that makes it bigger.
// A field left out takes the value of "defaults".
type Shape struct {
	Name string `json:"name"`
	// Gen is the generator of the input: "goscalegen" (the default; internal/testutil/goscalegen, Go only) or "rivus-bench" (the
	// `harness gen-scale` of rivus-bench, at the commit of scripts/bench/rivus-bench.version). Lang is the language of the input:
	// "go" (the default), "dart" or "rust". It is the language rivus is run with, too.
	Gen       string               `json:"gen"`
	Lang      string               `json:"lang"`
	GenShapes string               `json:"gen_shapes"` // -shapes of goscalegen, -shape of gen-scale
	Param     string               `json:"param"`      // the flag of the generator that grows (without the dash)
	Base      int                  `json:"base"`       // N
	Steps     int                  `json:"steps"`      // sizes: N, 2N, ... (2^(steps-1))N
	Fixed     map[string]flagValue `json:"fixed"`      // the other flags of the generator; the ones of the shape win
	Record    []string             `json:"record"`     // the work counts written down (the gated ones are always written)
	Gate      []string             `json:"gate"`       // the work counts whose ratio must not pass max_ratio
	MaxRatio  float64              `json:"max_ratio"`  // the limit of the ratio of a doubling
	// Limits is the limit of single gated counts of this shape, where the shape grows in its own way (see doc.go): a count
	// that is not in it has max_ratio. Only the shape's own, never the defaults'.
	Limits map[string]float64 `json:"limits"`

	// Max is the largest size the shape is measured at: the sizes above it are left out (0: none). Findings is the number of findings the output
	// must have at every size. Both are for a shape whose flows rivus follows only up to a size.
	Max      int  `json:"max"`
	Findings *int `json:"findings"`

	noGraph bool // do not time rivus index and rivus graph (see watchOptions)
}

// flagValue is the value of a fixed flag of a generator: an integer or a string (-wrap-arg of gen-scale) in the JSON.
type flagValue string

func (v *flagValue) UnmarshalJSON(b []byte) error {
	var n int
	if err := json.Unmarshal(b, &n); err == nil {
		*v = flagValue(strconv.Itoa(n))
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil || s == "" || strings.HasPrefix(s, "-") {
		return fmt.Errorf("a fixed flag must be an integer or a word, not %s", b)
	}
	*v = flagValue(s)
	return nil
}

// Config is the file of the shapes.
type Config struct {
	Defaults Shape   `json:"defaults"`
	Shapes   []Shape `json:"shapes"`
}

func loadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	if err := decodeStrict(b, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &c, c.resolve()
}

func decodeStrict(b []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// resolve fills each shape from the defaults and checks it. Zero shapes is an error: a gate that
// measures nothing must not pass.
func (c *Config) resolve() error {
	if len(c.Shapes) == 0 {
		return fmt.Errorf("no shape in the configuration")
	}
	if len(c.Defaults.Limits) > 0 {
		return fmt.Errorf("defaults: limits are only read in a shape (they would be dropped silently)")
	}
	if c.Defaults.Max != 0 || c.Defaults.Findings != nil {
		return fmt.Errorf("defaults: max and findings are only read in a shape (they would be dropped silently)")
	}
	seen := map[string]bool{}
	for i := range c.Shapes {
		s := &c.Shapes[i]
		d := c.Defaults
		s.Gen, s.Lang = firstOf(s.Gen, d.Gen, genGoscalegen), firstOf(s.Lang, d.Lang, "go")
		if s.Param == "" {
			s.Param = d.Param
		}
		if s.Steps == 0 {
			s.Steps = d.Steps
		}
		if s.MaxRatio == 0 {
			s.MaxRatio = d.MaxRatio
		}
		if s.Gate == nil {
			s.Gate = d.Gate
		}
		if s.Record == nil {
			s.Record = d.Record
		}
		fixed := map[string]flagValue{}
		for k, v := range d.Fixed {
			fixed[k] = v
		}
		for k, v := range s.Fixed {
			fixed[k] = v
		}
		s.Fixed = fixed
		switch {
		case s.Name == "":
			return fmt.Errorf("shape %d: no name", i)
		case seen[s.Name]:
			return fmt.Errorf("shape %s: twice", s.Name)
		case s.Gen != genGoscalegen && s.Gen != genBench:
			return fmt.Errorf("shape %s: gen must be %s or %s, not %q", s.Name, genGoscalegen, genBench, s.Gen)
		case s.Lang != "go" && s.Lang != "dart" && s.Lang != "rust":
			return fmt.Errorf("shape %s: lang must be go, dart or rust, not %q", s.Name, s.Lang)
		case s.Gen == genGoscalegen && s.Lang != "go":
			return fmt.Errorf("shape %s: goscalegen makes Go only; use gen %s for %s", s.Name, genBench, s.Lang)
		case s.GenShapes == "" || s.Param == "":
			return fmt.Errorf("shape %s: gen_shapes and param are needed", s.Name)
		case s.Base <= 0:
			return fmt.Errorf("shape %s: base must be positive", s.Name)
		case s.Steps < 2 || s.Steps > 6:
			return fmt.Errorf("shape %s: steps must be 2 to 6 (a ratio needs two sizes)", s.Name)
		case s.Max != 0 && s.Max < s.Base:
			return fmt.Errorf("shape %s: max %d is below base %d: nothing would be measured", s.Name, s.Max, s.Base)
		case s.Max != 0 && len(s.Gate) > 0 && s.Max < 2*s.Base:
			return fmt.Errorf("shape %s: max %d leaves one size, and a gate needs a ratio of two", s.Name, s.Max)
		case fixed[placeFlag] == placeDep && (s.Gen != genBench || s.Lang != "go"):
			return fmt.Errorf("shape %s: %s %s is made ready for Go of %s only: the dependency would not be read", s.Name, placeFlag, placeDep, genBench)
		case s.wrapdep() && s.Lang == "rust":
			return fmt.Errorf("shape %s: wrapdep is made ready for go and dart only", s.Name)
		case len(s.Gate) > 0 && s.MaxRatio <= 0:
			return fmt.Errorf("shape %s: max_ratio must be positive", s.Name)
		}
		if _, ok := fixed[s.Param]; ok {
			return fmt.Errorf("shape %s: %s is the grown parameter and also fixed", s.Name, s.Param)
		}
		for m, l := range s.Limits {
			if l <= 0 || !contains(s.Gate, m) {
				return fmt.Errorf("shape %s: limits.%s must be positive and name a gated count", s.Name, m)
			}
		}
		seen[s.Name] = true
	}
	return nil
}

// metrics is what is written down for the shape: record, then the gated ones that record lacks.
func (s *Shape) metrics() []string {
	var out []string
	have := map[string]bool{}
	for _, m := range append(append([]string{}, s.Record...), s.Gate...) {
		if !have[m] {
			have[m] = true
			out = append(out, m)
		}
	}
	return out
}

func (s *Shape) sizes() []int {
	var out []int
	for i := range s.Steps {
		if n := s.Base << i; s.Max == 0 || n <= s.Max {
			out = append(out, n)
		}
	}
	return out
}

const (
	genGoscalegen = "goscalegen"
	genBench      = "rivus-bench"
)

func firstOf(vs ...string) string {
	for _, v := range vs {
		if v != "" {
			return v
		}
	}
	return ""
}

// genArgs are the flags of the generator for size n; sorted, so that the same size is the same command.
func (s *Shape) genArgs(out string, n int) []string {
	args := []string{"-out", out, "-shapes", s.GenShapes, "-" + s.Param, fmt.Sprint(n)}
	if s.Gen == genBench {
		args = []string{"gen-scale", "-lang", s.Lang, "-shape", s.GenShapes, "-out", out, "-" + s.Param, fmt.Sprint(n)}
	}
	keys := make([]string, 0, len(s.Fixed))
	for k := range s.Fixed {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		args = append(args, "-"+k, string(s.Fixed[k]))
	}
	return args
}

func contains(l []string, v string) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}

// limitOf is the limit of the ratio of a gated count: the one of the shape for it, else max_ratio.
func (s *Shape) limitOf(metric string) float64 {
	if l, ok := s.Limits[metric]; ok {
		return l
	}
	return s.MaxRatio
}
