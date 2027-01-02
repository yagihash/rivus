// Package third is a dependency whose closures capture values: what is followed of them and what is noted.
package third

type Cfg struct{ V, W string }

type P func(*Cfg)

func WithV(s string) P { return func(c *Cfg) { c.V = s } }

// WithBoth carries s, a parameter, and not w, which it makes.
func WithBoth(s string) P {
	w := s + "x"
	return func(c *Cfg) { c.V, c.W = s, w }
}

func Into(dst *string) P { return func(c *Cfg) { *dst = c.V } }

func New(opts ...P) *Cfg {
	c := &Cfg{}
	for _, o := range opts {
		o(c)
	}
	return c
}

func Setter(dst *string) func(string) { return func(v string) { *dst = v } }

type hold struct{ fn func(*Cfg) }

func mk(s string) *hold { return &hold{func(c *Cfg) { c.V = s }} }

var mkv = mk

func MadeThroughValue(s string) *Cfg { c := &Cfg{}; mkv(s).fn(c); return c }
