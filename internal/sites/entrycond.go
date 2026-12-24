package sites

import (
	"reflect"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
	"github.com/yagihash/rivus/internal/model"
)

// The condition unless_arg_entry (model.ArgEntryCond) reads a map that a call is given, from the constants that write
// it. Two places are read, and nothing else:
//
//   - a literal in the call's own argument (an alloc that only index_stores of its entries and this call use);
//   - a top-level variable that is assigned once, by its own initializer, to such a literal, and that no
//     function of the project writes into, through the variable itself or through a local that holds it (`h[k] = v`,
//     `h.addAll(..)`): a const, a final, or a var that nothing assigns again.
//
// A map from a parameter, from a call's result, from a local variable or from a mutated global is not read: the
// condition does not hold, and the sink stays.

// entryEnv is what the condition needs of the whole program: the globals, which are read on first use.
type entryEnv struct {
	irsrc ir.Source
	// byPkg are the facts of the globals, by the package prefix of the functions scanned for them.
	byPkg map[string]map[string]*globalFact
	// writers are the symbols of the sinks that carry unless_header_set: calls that only write the body.
	writers map[string]bool
	// lastHeader is the reading of the function that the last unless_header_set was asked about.
	lastHeader *headerFn
	// lastForm is the SSA form of the function that the last fixedHostHolds was asked about.
	lastForm *irssa.Form
	// carriers are, for the types of a when_arg_type, the interfaces that the program can put a value of them in.
	carriers map[string]map[string]bool
	// origins are where the values come from in the function that the last argType was asked about.
	origins *originGraph
	// stores are the stores into the fields of the program, and fields what was read of them (writerwrap.go).
	stores map[fieldOf]*fieldStores
	fields map[string]bool
	// suppressed are the calls whose sink a condition took away, once for each call, category and condition.
	suppressed map[suppressedAt]struct{}
}

type suppressedAt struct {
	fn ir.FuncID
	// block and instr tell apart the calls that have no position (synthesized instructions).
	block, instr int
	pos          ir.Pos
	category     string
	reason       string
}

// suppress records that the condition took the sink of the call away (e is nil when no rule has a condition, and then
// nothing is taken away).
func (e *entryEnv) suppress(fn *ir.Func, at *IRRef, in ir.Instr, s model.Sink, reason string) {
	if e == nil {
		return
	}
	if e.suppressed == nil {
		e.suppressed = map[suppressedAt]struct{}{}
	}
	e.suppressed[suppressedAt{fn.ID, at.Block, at.Instr, in.Pos, s.Category, reason}] = struct{}{}
}

// suppressedCounts are the recorded sinks by language, category and condition.
func (e *entryEnv) suppressedCounts() []Suppressed {
	if e == nil || len(e.suppressed) == 0 {
		return nil
	}
	type key struct{ lang, category, reason string }
	n := map[key]int{}
	for a := range e.suppressed {
		n[key{string(ir.LangOf(a.fn)), a.category, a.reason}]++
	}
	out := make([]Suppressed, 0, len(n))
	for k, c := range n {
		out = append(out, Suppressed{k.lang, k.category, k.reason, c})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Lang != b.Lang {
			return a.Lang < b.Lang
		}
		if a.Category != b.Category {
			return a.Category < b.Category
		}
		return a.Reason < b.Reason
	})
	return out
}

// globalFact is what the functions say of a top-level variable.
type globalFact struct {
	addressed bool       // the address of the variable (or of a part of it) is taken
	stores    int        // global_store instructions of the variable, in any function
	initFn    ir.FuncID  // the function of the only store, when it is the variable's initializer
	mutated   bool       // an entry of the map is written, or the map is changed by a method
	entries   []mapEntry // the literal that the initializer builds
	litOK     bool       // entries is the whole of the map
	str       string     // the string that the initializer assigns
	strOK     bool       // it is a constant
}

type mapEntry struct {
	key   string
	keyOK bool // the key is a constant string
	value string
	valOK bool // the value is a constant string
}

func newEntryEnv(irsrc ir.Source, rules *model.Rules) *entryEnv {
	var e *entryEnv
	for sym, sinks := range rules.Sinks {
		for _, s := range sinks {
			if s.UnlessArgEntry == nil && s.UnlessArgValue == nil && s.UnlessHeaderSet == nil && !fixedHostCategory(s.Category) {
				continue
			}
			if e == nil {
				e = &entryEnv{irsrc: irsrc, byPkg: map[string]map[string]*globalFact{}, writers: map[string]bool{}}
			}
			if s.UnlessHeaderSet != nil {
				e.writers[sym] = true
			}
		}
	}
	return e
}

// holds reports whether the call has the map argument that the condition names, with the entry that makes the
// sink not apply.
func (e *entryEnv) holds(fn *ir.Func, in ir.Instr, hasRecv bool, c *model.ArgEntryCond) bool {
	off := 0
	if hasRecv {
		off = 1
	}
	at := -1
	if c.Named != "" {
		for i, n := range in.ArgNames {
			if n == c.Named && i >= off {
				at = i
			}
		}
	} else if c.Arg != nil {
		at = *c.Arg + off
	}
	if at < 0 || at >= len(in.Args) {
		return false
	}
	l := in.Args[at]
	def, ok := soleDef(fn, l)
	if !ok {
		return false
	}
	var entries []mapEntry
	switch def.Op {
	case ir.OpAlloc:
		entries, ok = literalEntries(fn, def.Dsts[0], func(u ir.Instr) bool { return u.Op == ir.OpCall && u.Pos == in.Pos })
	case ir.OpGlobalLoad:
		if e == nil {
			return false
		}
		entries, ok = e.globalEntries(def.Global)
	default:
		return false
	}
	return ok && entriesSatisfy(entries, c)
}

// entriesSatisfy: some entry names the key, and every entry that may name it (the key is unknown, or the same up to
// case) has a value that is a constant of the list. A later entry of the same key can win, so none may be another.
func entriesSatisfy(entries []mapEntry, c *model.ArgEntryCond) bool {
	found := false
	for _, en := range entries {
		if !en.keyOK {
			return false
		}
		if !c.KeyMatches(en.key) {
			continue
		}
		if !en.valOK || !c.ValueMatches(en.value) {
			return false
		}
		found = true
	}
	return found
}

// soleDef is the one instruction that writes the local.
func soleDef(fn *ir.Func, l ir.LocalID) (ir.Instr, bool) {
	var def ir.Instr
	n := 0
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			for _, d := range in.Dsts {
				if d == l {
					def = in
					n++
				}
			}
		}
	}
	return def, n == 1
}

// constString is the string that the local holds, when its one definition is a constant.
func constString(fn *ir.Func, l ir.LocalID) (string, bool) {
	def, ok := soleDef(fn, l)
	if !ok || def.Op != ir.OpConst || def.Const == nil || def.Const.Kind != ir.ConstString || def.Const.Truncated {
		return "", false
	}
	return def.Const.Value, true
}

// literalEntries reads the entries of the map that the alloc makes. The map must be only a literal: every use of
// it is a keyed index_store into it, or the use that isUse accepts (the call, or the store into the global).
func literalEntries(fn *ir.Func, alloc ir.LocalID, isUse func(ir.Instr) bool) ([]mapEntry, bool) {
	var out []mapEntry
	used := false
	for _, b := range fn.Blocks {
		for _, u := range b.Instrs {
			for k, a := range u.Args {
				if a != alloc {
					continue
				}
				switch {
				case u.Op == ir.OpIndexStore && k == 0 && len(u.Args) == 3 && u.Args[1] != alloc && u.Args[2] != alloc:
					key, keyOK := constString(fn, u.Args[1])
					val, valOK := constString(fn, u.Args[2])
					out = append(out, mapEntry{key: key, keyOK: keyOK, value: val, valOK: valOK})
				case isUse(u):
					used = true
				default:
					return nil, false
				}
			}
		}
		for _, v := range b.Term.Values {
			if v == alloc {
				return nil, false
			}
		}
	}
	return out, used
}

// globalEntries are the entries of the literal that the top-level variable is initialised with, when the variable
// is never assigned again and no map method or element store changes it.
func (e *entryEnv) globalEntries(name string) ([]mapEntry, bool) {
	g := e.assignedOnce(name)
	if g == nil || g.mutated || !g.litOK {
		return nil, false
	}
	return g.entries, true
}

// globalString is the constant string of the top-level variable, when the variable is never assigned again.
func (e *entryEnv) globalString(name string) (string, bool) {
	g := e.assignedOnce(name)
	if g == nil || !g.strOK {
		return "", false
	}
	return g.str, true
}

// assignedOnce is the fact of a top-level variable whose only assignment is its initializer, or nil.
func (e *entryEnv) assignedOnce(name string) *globalFact {
	pkg := pkgPrefix(name)
	facts, ok := e.byPkg[pkg]
	if !ok {
		facts = e.scan(pkg)
		e.byPkg[pkg] = facts
	}
	g := facts[name]
	if g == nil || g.stores != 1 || g.initFn == "" {
		return nil
	}
	return g
}

// pkgPrefix is `package:name/` of a symbol (a global, a function), or the whole text when it has no such prefix.
func pkgPrefix(sym string) string {
	if !strings.HasPrefix(sym, "package:") {
		return sym
	}
	if i := strings.IndexByte(sym, '/'); i > 0 {
		return sym[:i+1]
	}
	return sym
}

// mapMutators are the members of a Dart map that change it.
var mapMutators = map[string]bool{
	"[]=": true, "addAll": true, "addEntries": true, "putIfAbsent": true, "remove": true, "removeWhere": true,
	"clear": true, "update": true, "updateAll": true,
}

// scan reads the functions of the project and of the package pkg once, and notes what they do to the top-level
// variables they name.
func (e *entryEnv) scan(pkg string) map[string]*globalFact {
	facts := map[string]*globalFact{}
	get := func(name string) *globalFact {
		g := facts[name]
		if g == nil {
			g = &globalFact{}
			facts[name] = g
		}
		return g
	}
	for seq, n := 0, e.irsrc.Len(); seq < n; seq++ {
		h := e.irsrc.Head(seq)
		if h.Gone || (h.Dep && !strings.HasPrefix(string(h.ID), pkg)) {
			continue
		}
		fn := ir.Must(e.irsrc, ir.Ref{ID: h.ID, Seq: seq})
		loads := map[ir.LocalID]string{}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				switch in.Op {
				case ir.OpAddrOf:
					if in.Global != "" {
						get(in.Global).addressed = true
					}
				case ir.OpGlobalStore:
					g := get(in.Global)
					g.stores++
					if string(fn.ID) == in.Global+"$init" && len(in.Args) == 1 {
						g.initFn = fn.ID
						g.str, g.strOK = constString(fn, in.Args[0])
						if def, ok := soleDef(fn, in.Args[0]); ok && def.Op == ir.OpAlloc {
							g.entries, g.litOK = literalEntries(fn, def.Dsts[0], func(u ir.Instr) bool {
								return u.Op == ir.OpGlobalStore && u.Global == in.Global
							})
						}
					}
				case ir.OpGlobalLoad:
					if len(in.Dsts) == 1 {
						loads[in.Dsts[0]] = in.Global
					}
				}
			}
		}
		if len(loads) == 0 {
			continue
		}
		// the map seen through a local variable that holds it is the same map: `final h = g; h['k'] = v` writes g
		for changed := true; changed; {
			changed = false
			give := func(l ir.LocalID, name string) {
				if old, ok := loads[l]; !ok {
					loads[l] = name
					changed = true
				} else if old != name {
					// a local that may hold two globals: both may be written through it
					get(old).mutated, get(name).mutated = true, true
				}
			}
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					switch {
					case in.Op == ir.OpCopy && len(in.Args) == 1 && len(in.Dsts) == 1:
						if name, ok := loads[in.Args[0]]; ok {
							give(in.Dsts[0], name)
						}
					case in.Op == ir.OpStore && len(in.Args) == 2:
						if name, ok := loads[in.Args[1]]; ok {
							give(in.Args[0], name)
						}
					case in.Op == ir.OpLoad && len(in.Args) == 1 && len(in.Dsts) == 1:
						if name, ok := loads[in.Args[0]]; ok {
							give(in.Dsts[0], name)
						}
					}
				}
			}
		}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				for k, a := range in.Args {
					name, ok := loads[a]
					if !ok {
						continue
					}
					switch {
					case in.Op == ir.OpIndexStore && k == 0:
						get(name).mutated = true
					case in.Op == ir.OpCall && k == 0 && in.Callee != nil && mapMutators[memberName(in.Callee.Symbol)]:
						get(name).mutated = true
					}
				}
			}
		}
	}
	return facts
}

// memberName is the last name of a symbol: `dart:core#Map.addAll` is addAll.
func memberName(sym string) string {
	if i := strings.LastIndexAny(sym, ".#"); i >= 0 {
		return sym[i+1:]
	}
	return sym
}

// sameConditions: two sinks of a symbol say the same of when they apply, as far as the conditions that read values go.
func sameConditions(a, b model.Sink) bool {
	return reflect.DeepEqual(a.UnlessArgEntry, b.UnlessArgEntry) &&
		reflect.DeepEqual(a.UnlessArgValue, b.UnlessArgValue) &&
		reflect.DeepEqual(a.UnlessHeaderSet, b.UnlessHeaderSet)
}
