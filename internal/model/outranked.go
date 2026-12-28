package model

import (
	"cmp"
	"maps"
	"slices"
)

// What a user's row with match: implementations loses to the row of an implementation itself (ownrows.go) is counted while
// it is taken out, and is said in the report: the one who wrote the row takes it to be in effect at every implementation.

// outrankedShown is how many functions OutrankedRow names; the others are counted.
const outrankedShown = 20

// rowFrom is where a row of the index comes from. A row of the set as it is written has no implsOf.
type rowFrom struct {
	set *RuleSet
	// implsOf is the interface method whose row with match: implementations this row is a copy of.
	implsOf string
}

// byMatch reports whether the row is a copy that a row with match: implementations made.
func (f rowFrom) byMatch() bool { return f.implsOf != "" }

// setID names a rule file as FileSets does: a file that was given twice is one.
type setID struct {
	from   SetFrom
	origin string
}

func (rs *RuleSet) id() setID { return setID{rs.From, rs.Origin} }

// winners are the sides of the rows that won over a copy.
type winners struct{ bundled, user bool }

// add counts the row that won. A file of -rules or of the project is the user's, what rivus ships is bundled.
func (w *winners) add(f rowFrom) {
	if f.set.From == FromUser || f.set.From == FromProject {
		w.user = true
		return
	}
	w.bundled = true
}

func (w winners) any() bool { return w.bundled || w.user }

// outcome is what became of the copies of one row, of one fact, at one function.
type outcome struct {
	by winners
	// kept says that something of the fact is still in effect at the function.
	kept bool
}

type outrankedKey struct {
	file     setID
	method   string
	fact     string
	function string
}

// tally counts the copies of the rows with match: implementations: the users' rows, as a bundled file cannot write one.
type tally map[outrankedKey]outcome

// count records one copy of the fact at the function: by are the rows that took something from it, kept that not all.
func (t tally) count(copied rowFrom, fact, function string, by winners, kept bool) {
	k := outrankedKey{copied.set.id(), copied.implsOf, fact, function}
	o := t[k]
	o.by.bundled = o.by.bundled || by.bundled
	o.by.user = o.by.user || by.user
	o.kept = o.kept || kept || !by.any()
	t[k] = o
}

// lose is count for a fact that a copy keeps as a whole or not at all.
func (t tally) lose(copied rowFrom, fact, function string, by winners) {
	t.count(copied, fact, function, by, !by.any())
}

// rows are the rows of each file that lost something.
func (t tally) rows() map[setID][]OutrankedRow {
	type row struct {
		file   setID
		method string
	}
	lost := map[row]map[string][]LostFact{}
	// a fact of a row is in effect somewhere when one function keeps it
	somewhere, facts := map[outrankedKey]bool{}, map[outrankedKey]bool{}
	for _, k := range slices.SortedFunc(maps.Keys(t), func(a, b outrankedKey) int {
		return cmp.Or(cmp.Compare(a.function, b.function), cmp.Compare(slices.Index(factOrder, a.fact), slices.Index(factOrder, b.fact)))
	}) {
		o := t[k]
		of := outrankedKey{file: k.file, method: k.method, fact: k.fact}
		somewhere[of] = somewhere[of] || o.kept
		if !o.by.any() {
			continue
		}
		facts[of] = true
		r := row{k.file, k.method}
		if lost[r] == nil {
			lost[r] = map[string][]LostFact{}
		}
		if o.by.bundled {
			lost[r][k.function] = append(lost[r][k.function], LostFact{Fact: k.fact, To: ToBundled})
		}
		if o.by.user {
			lost[r][k.function] = append(lost[r][k.function], LostFact{Fact: k.fact, To: ToUser})
		}
	}
	out := map[setID][]OutrankedRow{}
	for _, r := range slices.SortedFunc(maps.Keys(lost), func(a, b row) int { return cmp.Compare(a.method, b.method) }) {
		// Only Go has implementations to expand a row over (Fit).
		o := OutrankedRow{RowName: RowName{Language: LangGo, Name: r.method}}
		for _, function := range slices.Sorted(maps.Keys(lost[r])) {
			if len(o.Functions) == outrankedShown {
				o.MoreFunctions++
				continue
			}
			o.Functions = append(o.Functions, OutrankedFunction{Name: function, Lost: lost[r][function]})
		}
		for of := range facts {
			if of.file == r.file && of.method == r.method && !somewhere[of] {
				o.everywhere = true
			}
		}
		out[r.file] = append(out[r.file], o)
	}
	return out
}

// Outranked are the rows with match: implementations of the user's file that lost something to the row of an
// implementation itself, in the order of their names. Fit finds them.
func (r *Rules) Outranked(rs *RuleSet) []OutrankedRow { return r.outranked[rs.id()] }
