package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// The calls of a function are all of them only when nothing else can make one. What the fixtures cannot tell apart (a
// case that something else keeps too) is told here, one condition at a time.
func TestSeenCalls(t *testing.T) {
	type program struct {
		fn    *sg.Func
		call  *sg.InstrInfo
		units *heldUnits
		c     *fieldConsts
	}
	for _, c := range []struct {
		name   string
		change func(*program)
		seen   bool
	}{
		{"an unexported function with its calls", func(*program) {}, true},
		{"a language the fields do not decide", func(p *program) { p.fn.ID = "rust:a::f" }, false},
		{"a function with a receiver", func(p *program) { p.fn.Recv = true }, false},
		{"a function of a dependency", func(p *program) { p.fn.Dep = true }, false},
		{"a function that other code calls", func(p *program) { p.c.external[p.fn] = true }, false},
		{"a unit with an instruction that is not read", func(p *program) { p.units.unread["lib"] = true }, false},
		{"an exported function of a library", func(p *program) { p.fn.Exported = true }, false},
		{"an exported function of a program", func(p *program) { p.fn.Exported, p.units.starts["lib"] = true, true }, true},
		{"a goroutine", func(p *program) { p.call.Go = true }, false},
		{"a deferred call", func(p *program) { p.call.Defer = true }, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := program{
				fn:    &sg.Func{ID: "lib/a.go:f"},
				call:  &sg.InstrInfo{},
				units: &heldUnits{starts: map[string]bool{}, unread: map[string]bool{}},
				c:     &fieldConsts{callers: map[*sg.Func][]*sg.Instr{}, external: map[*sg.Func]bool{}},
			}
			p.fn.Pos.File = "lib/a.go"
			p.c.callers[p.fn] = []*sg.Instr{{IR: p.call}}
			c.change(&p)
			if _, seen := p.units.seenCalls(p.c, p.fn); seen != c.seen {
				t.Errorf("seen = %v, want %v", seen, c.seen)
			}
		})
	}
}
