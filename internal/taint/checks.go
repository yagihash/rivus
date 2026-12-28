package taint

import (
	"iter"
	"slices"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// This file holds what the sanitizers on a way did to a parameter's element, to be done to the caller's labels once
// they are known: a set of check marks while every sanitizer is one whose order does not change the answer, and else
// a table of what comes out for each label that goes in. Nothing is forgotten however long the way is.

// op is "drop these labels, and where something was dropped attach these".
type op struct {
	drops []string
	adds  []string
	// scoped: the sanitizer has neutralises. A value that went through another scoped sanitizer before has the
	// label that one gave, and this one adds its own to it (chained sanitizers: each neutralises its own categories).
	scoped bool
}

// opOf is what a check of the rules does to a value.
func opOf(c model.Sanitizer) op {
	return op{drops: c.Drops, adds: c.Adds, scoped: c.Neutralises != nil}
}

// everyCheck is every check that the rules have, those of functions and those of sources.
func everyCheck(rules *model.Rules) iter.Seq[model.Sanitizer] {
	return func(yield func(model.Sanitizer) bool) {
		for _, rows := range rules.Sanitizers {
			for _, r := range rows {
				if !yield(r) {
					return
				}
			}
		}
		for _, r := range rules.SourceChecks {
			if !yield(r) {
				return
			}
		}
	}
}

func (o op) drops1(label string) bool {
	for _, d := range o.drops {
		if d == "*" || d == label {
			return true
		}
	}
	return false
}

// text is the operation as an element is printed.
func (o op) text() string {
	e := strings.Join(o.drops, ",") + "+" + strings.Join(o.adds, ",")
	if o.scoped {
		e += "+s"
	}
	return e
}

// mark says that a value passed a check: a sanitizer that drops the label from (or "*", every label) gave it name,
// or, when name is empty, none. gate: the sanitizer has no neutralises.
type mark struct {
	from, name string
	gate       bool
}

func (m mark) op() op {
	o := op{drops: []string{m.from}, scoped: !m.gate}
	if m.name != "" {
		o.adds = []string{m.name}
	}
	return o
}

func compareMarks(a, b mark) int {
	if c := strings.Compare(a.from, b.from); c != 0 {
		return c
	}
	if c := strings.Compare(a.name, b.name); c != 0 {
		return c
	}
	switch {
	case a.gate == b.gate:
		return 0
	case b.gate:
		return -1
	}
	return 1
}

// commutes says whether the operation can be a mark: applied before or after any other operation that is a mark,
// it gives the same answer. That holds when it drops no label that a sanitizer adds, adds at most one label (only
// with neutralises), every sanitizer with neutralises that adds that label drops nothing it does not drop (another
// sanitizer chains onto the label by what all of them drop), and the sanitizers with neutralises that drop what it
// drops fit it: they drop exactly the same when it adds a label, and nothing else when it has neutralises and adds
// none.
func (o op) commutes(rules *model.Rules) bool {
	if len(o.adds) > 1 || len(o.adds) == 1 && !o.scoped {
		return false
	}
	if rules == nil {
		return true
	}
	for _, d := range o.drops {
		if rules.Added[d] {
			return false
		}
	}
	if !o.scoped {
		return true
	}
	within := func(a, b []string) bool {
		return !slices.ContainsFunc(a, func(x string) bool { return !slices.Contains(b, x) })
	}
	for _, a := range o.adds {
		if d := rules.Derived[a]; d != nil && !within(d.From, o.drops) {
			return false
		}
	}
	for r := range everyCheck(rules) {
		if r.Neutralises == nil || len(r.Adds) == 0 || !slices.ContainsFunc(r.Drops, o.drops1) {
			continue
		}
		if !within(r.Drops, o.drops) || len(o.adds) == 1 && !within(o.drops, r.Drops) {
			return false
		}
	}
	return true
}

// checkPair is the marks or, when a sanitizer on the way is not one that can be a mark, the table that does what all
// of them did in turn. At most one of the two is not empty. The marks are sorted and without repeats.
type checkPair struct {
	marks []mark
	table checkTableRows
}

// checkID is a pair written as a text in the table of strings: equal pairs have equal numbers. 0 is the pair that
// changes nothing.
type checkID = strID

// The separators of a written pair: between marks or rows, between the parts of one, and before a table.
const (
	checkItem   = "\x1e"
	checkPart   = "\x1f"
	checkTabled = "\x1d"
)

// newCheck is the pair of the marks, in any order, or of the table, written down.
func newCheck(marks []mark, table checkTableRows) checkID {
	marks = slices.Clone(marks)
	slices.SortFunc(marks, compareMarks)
	marks = slices.Compact(marks)

	var items []string
	for _, m := range marks {
		items = append(items, writeParts(m.from, m.name, strconv.FormatBool(m.gate)))
	}
	for _, r := range table {
		parts := []string{r.in.label, r.in.from}
		for _, o := range r.out {
			parts = append(parts, o.label, o.from)
		}
		items = append(items, writeParts(parts...))
	}
	text := strings.Join(items, checkItem)
	if len(table) > 0 {
		text = checkTabled + text
	}
	return intern(text)
}

// writeParts quotes the parts, so that a label may have any character, a separator too.
func writeParts(parts ...string) string {
	for i, p := range parts {
		parts[i] = strconv.Quote(p)
	}
	return strings.Join(parts, checkPart)
}

func readParts(item string) []string {
	parts := strings.Split(item, checkPart)
	for i, p := range parts {
		parts[i], _ = strconv.Unquote(p) // what writeParts wrote
	}
	return parts
}

// readCheck reads the pair back.
func readCheck(c checkID) checkPair {
	var p checkPair
	text := c.str()
	if text == "" {
		return p
	}
	text, tabled := strings.CutPrefix(text, checkTabled)
	for _, item := range strings.Split(text, checkItem) {
		parts := readParts(item)
		if !tabled {
			p.marks = append(p.marks, mark{parts[0], parts[1], parts[2] == "true"})
			continue
		}
		r := checkRow{in: labelState{parts[0], parts[1]}}
		for i := 2; i+1 < len(parts); i += 2 {
			r.out = append(r.out, labelState{parts[i], parts[i+1]})
		}
		p.table = append(p.table, r)
	}
	return p
}

// checkText is what the pair does as an element is printed.
func checkText(c checkID) string {
	p := readCheck(c)
	var parts []string
	for _, m := range p.marks {
		parts = append(parts, m.op().text())
	}
	for _, r := range p.table {
		var out []string
		for _, o := range r.out {
			out = append(out, o.String())
		}
		parts = append(parts, r.in.String()+">"+strings.Join(out, ","))
	}
	return strings.Join(parts, ";")
}

// checkDrops are the labels that the pair takes off a value that no sanitizer marked before, once each.
func checkDrops(c checkID) []string {
	p := readCheck(c)
	var out []string
	add := func(d string) {
		if d == "" {
			d = "*"
		}
		if !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	for _, m := range p.marks {
		add(m.from)
	}
	for _, r := range p.table {
		if r.in.from == "" && !slices.Contains(r.out, r.in) {
			add(r.in.label)
		}
	}
	return out
}

// checkOfOp is the pair of one sanitizer operation.
func checkOfOp(o op, rules *model.Rules) checkID {
	if !o.commutes(rules) {
		return newCheck(nil, tableOfOp(o, rules))
	}
	name := ""
	if len(o.adds) == 1 {
		name = o.adds[0]
	}
	var marks []mark
	for _, from := range o.drops {
		marks = append(marks, mark{from, name, !o.scoped})
	}
	return newCheck(marks, nil)
}

// thenCheck is the one pair that does what c and then next do. Labels and marks are finitely many for finitely many
// sanitizers, so are the pairs, and recursion and joins reach a fixed point.
func thenCheck(c, next checkID, rules *model.Rules) checkID {
	switch {
	case c == 0:
		return next
	case next == 0:
		return c
	}
	a, b := readCheck(c), readCheck(next)
	if a.table == nil && b.table == nil {
		return newCheck(slices.Concat(a.marks, b.marks), nil)
	}
	return newCheck(nil, a.asTable(rules).then(b.asTable(rules)))
}

// applyCheck does what the pair does to a concrete element of the caller.
func applyCheck(c checkID, actual Elem, rules *model.Rules) []Elem {
	p := readCheck(c)
	if p.table != nil {
		return p.table.applyTo(actual, rules)
	}
	cur := []Elem{actual}
	for _, m := range p.marks {
		var next []Elem
		for _, e := range cur {
			for _, x := range m.op().step(labelState{e.Label(), e.markedFrom()}, rules) {
				next = append(next, x.elem(e))
			}
		}
		cur = next
	}
	return cur
}
