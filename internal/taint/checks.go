package taint

import (
	"slices"
	"strconv"
	"strings"
	"sync"
)

// This file holds what the sanitizers on a way did to the check marks of a value, as one pair (marks removed,
// marks added). Two pairs one after the other are again one pair, so nothing is forgotten however long the way is,
// which the list of operations of a parameter's element cannot say (maxOps). The analysis does not use it yet.

// mark says that a value passed a check: a sanitizer that drops the label from (or "*", every label) gave it name.
// A mark with an empty name is one that every rule hides: the sanitizer dropped the label and added none. A mark
// that no rule hides is carried as well, since the labels that are shown are made of the names.
type mark struct{ from, name string }

func compareMarks(a, b mark) int {
	if c := strings.Compare(a.from, b.from); c != 0 {
		return c
	}
	return strings.Compare(a.name, b.name)
}

// checkPair takes marks M to (M without the marks named in remove) plus add. Both are sorted and without repeats.
type checkPair struct {
	remove []string
	add    []mark
}

// checkID is the number of a pair: equal pairs have equal numbers. 0 is the pair that changes nothing.
type checkID uint32

var checkTable = struct {
	mu    sync.RWMutex
	ids   map[string]checkID
	pairs []checkPair
}{ids: map[string]checkID{"": 0}, pairs: []checkPair{{}}}

// newCheck is the number of the pair. An empty name in remove is ignored: a dropped value does not come back.
func newCheck(remove []string, add []mark) checkID {
	remove = slices.Clone(remove)
	slices.Sort(remove)
	remove = slices.DeleteFunc(slices.Compact(remove), func(n string) bool { return n == "" })
	add = slices.Clone(add)
	slices.SortFunc(add, compareMarks)
	add = slices.Compact(add)

	// quoted: a label may have any character but `&`
	var k []byte
	for _, n := range remove {
		k = strconv.AppendQuote(k, n)
	}
	if len(add) > 0 {
		k = append(k, '+')
	}
	for _, m := range add {
		k = strconv.AppendQuote(strconv.AppendQuote(k, m.from), m.name)
	}

	checkTable.mu.Lock()
	defer checkTable.mu.Unlock()
	if id, ok := checkTable.ids[string(k)]; ok {
		return id
	}
	id := checkID(len(checkTable.pairs))
	checkTable.pairs = append(checkTable.pairs, checkPair{remove, add})
	checkTable.ids[string(k)] = id
	return id
}

// pair is the pair of a number. Its slices are shared: do not write into them.
func (c checkID) pair() checkPair {
	checkTable.mu.RLock()
	defer checkTable.mu.RUnlock()
	return checkTable.pairs[c]
}

// checkOfOp is the pair of one sanitizer operation: a mark for each dropped label and added label.
func checkOfOp(o op) checkID {
	adds := o.adds
	if len(adds) == 0 {
		adds = []string{""}
	}
	var add []mark
	for _, from := range o.drops {
		for _, name := range adds {
			add = append(add, mark{from, name})
		}
	}
	return newCheck(nil, add)
}

// apply is the marks after the pair, for a value that had marks.
func (c checkID) apply(marks []mark) []mark {
	p := c.pair()
	out := slices.Clone(p.add)
	for _, m := range marks {
		if _, removed := slices.BinarySearch(p.remove, m.name); !removed {
			out = append(out, m)
		}
	}
	slices.SortFunc(out, compareMarks)
	return slices.Compact(out)
}

// then is the one pair that does what c and then next do.
func (c checkID) then(next checkID) checkID {
	switch {
	case c == 0:
		return next
	case next == 0:
		return c
	}
	a, b := c.pair(), next.pair()
	return newCheck(slices.Concat(a.remove, b.remove), next.apply(a.add))
}

// joinChecks is the pairs of a value where two ways meet. The pairs stay apart, each with what one way did: a value
// is hidden from a rule only if every one of them hides it, so a mark of one way does not speak for the other. The
// result is in the order of the numbers, which says nothing about the pairs.
func joinChecks(a, b []checkID) []checkID {
	out := slices.Concat(a, b)
	slices.Sort(out)
	return slices.Compact(out)
}

// markedLabel is the label that is shown for a value of the label with the marks: the names of the marks that
// apply to it, in order and joined by `&`, or the label itself when none does. false: every rule hides the value.
func markedLabel(label string, marks []mark) (string, bool) {
	var names []string
	for _, m := range marks {
		if m.from != "*" && m.from != label {
			continue
		}
		if m.name == "" {
			return "", false
		}
		names = append(names, m.name)
	}
	if len(names) == 0 {
		return label, true
	}
	slices.Sort(names)
	return strings.Join(slices.Compact(names), "&"), true
}
