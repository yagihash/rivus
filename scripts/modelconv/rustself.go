package main

import (
	"maps"
	"slices"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// A model file of Rust always counts self as arg0, as a rule file with self_first does, so the positions of a row are
// written as they are. A rule file without it gives them another meaning on a call through a trait, so its rows may name
// the functions of types and free functions only. The converter cannot tell those from the methods of a trait by their
// names: the test of the bundled files does, by what each function is of. On any function it also gives another meaning to
// a move to `arg0.content`, which cannotSayOfSelf leaves out.

// selfFirst carries self_first of the file over: a model file says it by its language, so a file of another language
// that sets it cannot be said. It is counted once for the file, whose rows are still written.
func (c *converter) selfFirst() {
	if !c.rs.SelfFirst {
		return
	}
	if c.lang != "rust" {
		c.left["self_first"]++
		return
	}
	c.done.SelfFirst = true
}

// cannotSayOfSelf is what the moves of a row of Rust say that a model file reads otherwise than the rule file does:
// "recv", which a model file reads as arg0, and "arg0.content without self_first". What is written to the content of
// the receiver goes there only, while without self_first the whole of arg0 is written too.
func (c *converter) cannotSayOfSelf(p model.Propagator) []string {
	if c.lang != "rust" {
		return nil
	}
	var positions []string
	for _, f := range slices.Concat(p.Flows, p.NumericFlows) {
		positions = append(positions, f.From, f.To)
	}
	for _, call := range p.Calls {
		positions = append(positions, call.Fn, call.Ret, call.Throw)
		positions = append(positions, call.With...)
		positions = slices.AppendSeq(positions, maps.Values(call.Writes))
	}
	var out []string
	if slices.ContainsFunc(positions, func(s string) bool { return modelfile.ReceiverAsArg0(s) != s }) {
		out = append(out, "recv")
	}
	if !c.rs.SelfFirst && slices.ContainsFunc(positions, func(s string) bool {
		to, err := model.ParseDest(s)
		return err == nil && to.Content && to.AtReceiver(true) && !to.AtReceiver(false)
	}) {
		out = append(out, "arg0.content without self_first")
	}
	return out
}
