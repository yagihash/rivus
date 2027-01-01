// Package descendstore goes down a map of any in a loop, telling the types apart, and writes into the map that it ends
// at. The value that is written may be the map that the loop read from, so what an element holds may be held by an
// element of that element, and so on without end.
package descendstore

import "example.com/cases/lib"

type parser struct {
	mapping map[string]any
	context []string
}

func (p *parser) set(key string, value any) {
	hash := p.mapping
	for _, k := range p.context {
		switch t := hash[k].(type) {
		case []map[string]any:
			hash = t[len(t)-1]
		case map[string]any:
			hash = t
		}
	}
	hash[key] = value
}

// Set finds what is written at the end of the descent.
func Set() {
	p := &parser{mapping: map[string]any{}}
	p.set("a", lib.Source()) // @source(set)
	s, _ := p.mapping["a"].(string)
	lib.Sink(s) // @sink(set)
}

// setTwice descends twice, and writes at the end of both.
func (p *parser) setTwice(key string, value any) {
	hash := p.mapping
	for _, k := range p.context {
		switch t := hash[k].(type) {
		case []map[string]any:
			hash = t[len(t)-1]
		case map[string]any:
			hash = t
		}
	}
	other := hash
	for _, k := range p.context {
		if t, ok := other[k].(map[string]any); ok {
			t[k] = hash
			other = t
		}
	}
	other[key] = value
	hash[key] = other
}

func SetTwice() {
	p := &parser{mapping: map[string]any{}}
	p.setTwice("a", lib.Source()) // @source(twice)
	s, _ := p.mapping["a"].(string)
	lib.Sink(s) // @sink(twice)
}
