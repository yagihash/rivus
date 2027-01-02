package sites

import (
	"maps"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/fingerprint"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/valuecalls"
)

// IRRef is the place of a site in the IR.
//
// Func names the function, and does not hold its IR: the IR is asked of the Source when it is needed.
type IRRef struct {
	Func  ir.Ref
	Block int
	Instr int
	// Param is the index of the parameter of a parameter source, else -1.
	Param int
}

// IRInstr identifies an instruction of the IR.
type IRInstr struct {
	Func         ir.FuncID
	Block, Instr int
}

// IRParam identifies a parameter of a function of the IR.
type IRParam struct {
	Func  ir.FuncID
	Index int
}

// Enumerate finds all source and sink sites in the functions of the program
// that belong to the code being analysed. The texts come from the language's
// Texts. Level L0 (rule matching on resolved symbols) plus the L1 literal
// mark: it needs neither a call graph nor any data flow analysis, so it is
// fast. Every site has a stable ID and a fingerprint.
func Enumerate(irsrc ir.Source, texts ir.Texts, rules *model.Rules) *Result {
	valuecalls.Resolve(irsrc)
	return enumerateOnly(irsrc, texts, rules, nil)
}

// enumerateOnly is Enumerate without the resolution of the calls of function values, and, when only is not nil, of the
// functions of only alone and without the callback sources.
func enumerateOnly(irsrc ir.Source, texts ir.Texts, rules *model.Rules, only map[ir.FuncID]bool) *Result {
	return enumerateIn(irsrc, texts, rules, only, false)
}

// enumerateIn is enumerateOnly over the functions of the project, or, with deps, over those of the dependencies, of
// which only the sinks are listed (depsinks.go).
func enumerateIn(irsrc ir.Source, texts ir.Texts, rules *model.Rules, only map[ir.FuncID]bool, deps bool) *Result {
	prog := irsrc.Header()
	res := &Result{
		ByIRInstr: map[IRInstr][]*Site{},
		ByIRParam: map[IRParam][]*Site{},
		ByID:      map[string]*Site{},
	}
	res.ProjectRoot = ir.ProjectRootOf(irsrc)
	canon := prog.CanonType()
	res.Canon = canon
	known := namedKnown(irsrc, rules)
	entries := newEntryEnv(irsrc, rules)
	// the field rules by the type behind its aliases
	fields := rules.Fields
	if len(prog.TypeAliases) > 0 {
		fields = make(map[string][]model.Source, len(rules.Fields))
		for k, v := range rules.Fields {
			k = CanonFieldKey(canon, k)
			fields[k] = append(fields[k], v...)
		}
	}
	res.Fields = fields
	fieldSinkPaths := slices.Sorted(maps.Keys(rules.FieldSinks))
	var callbacks map[ir.FuncID][]callbackTarget
	var exits map[ir.FuncID][]model.Sink
	if only == nil && !deps {
		callbacks = callbackTargets(irsrc, rules, res)
		exits = exitTargets(irsrc, rules, res)
	}
	for seq, n := 0, irsrc.Len(); seq < n; seq++ {
		head := irsrc.Head(seq)
		if head.Gone || only != nil && !only[head.ID] {
			continue
		}
		if head.Dep != deps {
			// Sites are listed in the functions of the project only (those of the dependencies are a list of their own)
			if head.Dep {
				res.DependencyFunctions++
			}
			continue
		}
		fnRef := ir.Ref{ID: head.ID, Seq: seq}
		fn := ir.Must(irsrc, fnRef)
		var raw []*Site
		order := 0
		add := func(s *Site) {
			s.Func = string(fn.ID)
			s.order = order
			order++
			raw = append(raw, s)
		}
		var rowCalls []rowCall
		var writes *fieldWrites // made at the first assignment to a field
		declared := 0
		for _, p := range fn.Params {
			if !p.Captured {
				declared++
			}
		}
		paramPos := func(i int) ir.Pos {
			for _, in := range fn.Blocks[0].Instrs {
				if in.Op == ir.OpParam && in.Index == i {
					return in.Pos
				}
			}
			return ir.Pos{}
		}

		param := func(kind, sym string, src model.Source, i int) {
			add(&Site{Role: RoleSource, Kind: kind, Symbol: sym, Labels: src.Labels, Src: []model.Source{src}, irpos: paramPos(i), IR: &IRRef{Func: fnRef, Param: i}})
		}
		rowParams(fn, rules, declared, param)
		if ts := callbacks[fn.ID]; len(ts) > 0 {
			idx := callbackParamIndexes(fn)
			for _, t := range ts {
				from, to := t.span(len(idx))
				for k := from; k <= to; k++ {
					add(&Site{Role: RoleSource, Kind: model.KindCallbackParam, Symbol: t.symbol, Labels: t.src.Labels, Src: []model.Source{t.src}, irpos: paramPos(idx[k]), IR: &IRRef{Func: fnRef, Param: idx[k]}})
				}
			}
		}
		typeParams(fn, rules, canon, param)
		for _, st := range exitSites(exits[fn.ID], fnRef, fn) {
			add(st)
		}
		for bi, b := range fn.Blocks {
			for ii, in := range b.Instrs {
				at := &IRRef{Func: fnRef, Block: bi, Instr: ii, Param: -1}
				switch in.Op {
				case ir.OpCall:
					// what an `await for` or a member of a stream (`first`, `toList`) receives is handed to the code as a parameter of
					// a handler is: a server is read this way as well as listened to. A call has a type only for this.
					if in.Type != "" {
						for _, src := range rules.ParamTypes {
							if src.Type == string(in.Type) || canon.Canon(src.Type) == canon.Canon(string(in.Type)) {
								add(&Site{Role: RoleSource, Kind: model.KindParamType, Symbol: string(in.Type), Labels: src.Labels, Src: []model.Source{src}, IR: at, irpos: in.Pos})
							}
						}
					}
					if in.Callee.Kind == ir.CalleeValue {
						// A call of a function value: the rules apply to the functions
						// it may reach, each its own site.
						vin := in
						vin.Args = in.Args[min(1, len(in.Args)):]
						vin.ArgNames = nil
						for _, c := range in.Callee.ValueCands {
							sym := c.Symbol
							if sym == "" {
								continue
							}
							if srcs := rules.CallSources[sym]; len(srcs) > 0 {
								add(&Site{Role: RoleSource, Kind: model.KindCallResult, Symbol: sym, Labels: labelsOf(srcs), IR: at, Src: srcs, irpos: in.Pos, Callee: string(c.ID)})
							}
							for _, sinks := range byCategory(CallShape{HasRecv: c.Recv}, sinksAt(fn, vin, c.Recv, rules.Sinks[sym], canon, known, entries, at, sym)) {
								add(&Site{Role: RoleSink, Kind: "call", Symbol: sym, Category: sinks[0].Category, Categories: categoriesOf(sinks), Labels: acceptsOf(sinks), IR: at, Sink: sinks, irpos: in.Pos, Callee: string(c.ID)})
							}
						}
						continue
					}
					sym := in.Callee.Symbol
					if sym == "" {
						continue
					}
					entries.noteFixedURL(res, fn, IRInstr{Func: fn.ID, Block: bi, Instr: ii}, in)
					if srcs := rules.CallSources[sym]; len(srcs) > 0 {
						add(&Site{Role: RoleSource, Kind: model.KindCallResult, Symbol: sym, Labels: labelsOf(srcs), IR: at, Src: srcs, irpos: in.Pos})
					}
					// a static call of a function that is not the one of sym is direct to one implementation
					direct := in.Callee.Kind == ir.CalleeStatic && in.Callee.Func != "" && string(in.Callee.Func) != sym
					// what is assumed of the functions given to an implementation whose rows stand for it is what its
					// rows say, added below, not what the name of the method says
					implOnly := direct && !rules.HasModel(sym) && !hasBody(irsrc, in.Callee.Func, rules) && rules.ImplRow(string(in.Callee.Func)) != ""
					if (len(rules.Sinks) > 0 || len(rules.CallSources) > 0) && hasFuncOperand(fn, in) && !implOnly {
						rowCalls = append(rowCalls, rowCall{at: at, in: in, sym: sym})
					}
					hasRecv := in.Callee.Kind == ir.CalleeDynamic || (in.Callee.Kind == ir.CalleeStatic && in.Callee.Recv)
					shape := CallShape{Dynamic: in.Callee.Kind == ir.CalleeDynamic, HasRecv: hasRecv}
					ownSinks, taken := sinksAndTaken(fn, in, hasRecv, rules.Sinks[sym], canon, known, entries, at, sym)
					own := IRInstr{Func: fn.ID, Block: bi, Instr: ii}
					entries.saySafe(own, taken)
					for _, sinks := range byCategory(shape, ownSinks) {
						add(&Site{Role: RoleSink, Kind: "call", Symbol: sym, Category: sinks[0].Category, Categories: categoriesOf(sinks), Labels: acceptsOf(sinks), IR: at, Sink: sinks, irpos: in.Pos})
					}
					if in.Callee.Kind == ir.CalleeDynamic || direct {
						// A call through an interface: the rules also apply to the
						// implementations it may reach, each its own site.
						// The interface of the project is what is called; the sink may be
						// the method of a type of the standard library or a dependency.
						// (of a direct call, the rows of an implementation that keeps its body are those of sym, and only one
						// whose body was left out has others)
						ids := in.Callee.Candidates
						if direct {
							ids = []ir.FuncID{in.Callee.Func}
						}
						for _, id := range ids {
							csym := string(id)
							h, ok := ir.HeadOf(irsrc, id)
							name := ""
							if !hasBody(irsrc, id, rules) {
								name = rules.ImplRow(csym)
							}
							if name != "" {
								// the body was left out: its rows are all there is of it, so the values it returns
								// that are a source, and the functions it is given, are those of its rows too
								csym = name
								if srcs := rules.CallSources[name]; len(srcs) > 0 && len(rules.CallSources[sym]) == 0 && name != sym {
									add(&Site{Role: RoleSource, Kind: model.KindCallResult, Symbol: name, Labels: labelsOf(srcs), IR: at, Src: srcs, irpos: in.Pos, Callee: string(id)})
								}
								if !rules.HasModel(sym) && hasFuncOperand(fn, in) {
									rowCalls = append(rowCalls, rowCall{at: at, in: in, sym: name})
								}
							} else if ok {
								if direct {
									continue
								}
								csym = h.Symbol
							}
							if csym == "" || csym == sym {
								continue
							}
							// a sink of the implementation that says what the sink of the interface method says (the same
							// positions, category and labels) adds no site: the call has one finding, not one for each
							// name it is written under
							implShape := CallShape{Dynamic: shape.Dynamic, HasRecv: true}
							implSinks, taken := sinksAndTaken(fn, in, true, rules.Sinks[csym], canon, known, entries, at, csym, sym)
							// a dynamic call may reach another implementation, so the rows of one say nothing of the call
							if direct {
								entries.saySafe(own, taken)
							}
							for _, sinks := range byCategory(implShape, uncovered(implShape, implSinks, ownSinks)) {
								add(&Site{Role: RoleSink, Kind: "call", Symbol: csym, Category: sinks[0].Category, Categories: categoriesOf(sinks), Labels: acceptsOf(sinks), IR: at, Sink: sinks, irpos: in.Pos, Callee: string(id)})
							}
						}
					}
				case ir.OpFieldLoad, ir.OpFieldStore, ir.OpAddrOf:
					if in.Op == ir.OpFieldStore && len(fieldSinkPaths) > 0 {
						if writes == nil {
							writes = newFieldWrites(fn, canon, rules.FieldSinks, fieldSinkPaths)
						}
						pos := in.Pos
						if pos.IsZero() {
							pos = in.AddrPos
						}
						for _, st := range fieldWriteSites(writes.of(in), at, pos) {
							add(st)
						}
					}
					key := InstrFieldKey(canon, fn, &in)
					if key == "" {
						continue
					}
					srcs := model.FieldSources(fields, key)
					if len(srcs) > 0 {
						pos := in.Pos
						if !in.AddrPos.IsZero() {
							pos = in.AddrPos
						}
						add(&Site{Role: RoleSource, Kind: model.KindField, Symbol: key, Labels: labelsOf(srcs), IR: at, Src: srcs, irpos: pos})
					}
				}
			}
		}
		// the sinks of the functions that the calls are given (after the other sites, to see which the call has)
		for _, rc := range rowCalls {
			for _, st := range givenSinks(irsrc, fn, rc, rules, canon, known, entries, raw) {
				add(st)
			}
		}
		if deps {
			// a source in a dependency is not one of the program's inputs
			raw = slices.DeleteFunc(raw, func(s *Site) bool { return s.Role != RoleSink })
		}
		if len(raw) == 0 {
			continue
		}
		res.finishIR(fn, texts, raw)
	}
	sort.SliceStable(res.Sites, func(i, j int) bool {
		a, b := res.Sites[i], res.Sites[j]
		if a.Position.File != b.Position.File {
			return a.Position.File < b.Position.File
		}
		if a.Position.Offset != b.Position.Offset {
			return a.Position.Offset < b.Position.Offset
		}
		return a.ID < b.ID
	})
	if !deps {
		res.keepHeaders(irsrc, entries)
		res.safeByCondition = entries.safe
	}
	res.SuppressedByCondition = entries.suppressedCounts()
	return res
}

// CanonFieldKey is the key of a field rule by the type behind its aliases.
func CanonFieldKey(canon ir.TypeCanon, key string) string {
	if i := strings.LastIndexByte(key, '.'); i > 0 {
		return canon.Canon(key[:i]) + key[i:]
	}
	return key
}

// InstrFieldKey is the key by which the field rules meet the instruction in of fn: the field that it loads, stores or
// takes the address of. "" for any other instruction, and where the base has no type with fields of its own to name.
func InstrFieldKey(canon ir.TypeCanon, fn *ir.Func, in *ir.Instr) string {
	field := in.Field
	switch in.Op {
	case ir.OpFieldLoad, ir.OpFieldStore:
	case ir.OpAddrOf:
		if len(in.Path) == 0 || in.Path[0].Kind != ir.StepField {
			return ""
		}
		field = in.Path[0].Field
	default:
		return ""
	}
	if len(in.Args) == 0 {
		return ""
	}
	return fieldKeyOf(canon.Canon(string(fn.Locals[in.Args[0]].Type)), field)
}

// TypeKey is the name of the type typ (canonical) as the field rules write it ("pkg.Type"), and "" for a type that has no
// fields of its own to name: a pointer and a reference are the type they point to, the arguments of a generic type are
// left out.
func TypeKey(typ string) string {
	key := fieldKeyOf(typ, "*")
	return strings.TrimSuffix(key, ".*")
}

// fieldKeyOf is the key of a field in the rules, "pkg/path.Type.field" (Rust: "crate::module::Type.field"), from
// the type of the base (a struct or a pointer to one) as the IR writes it.
func fieldKeyOf(typ, field string) string {
	typ = strings.TrimPrefix(typ, "*")
	if typ == "" || field == "" {
		return ""
	}
	if strings.Contains(typ, "::") {
		// A Rust type, "crate::module::Type" (a reference, "&T" or "&mut T", is the type it points to; the arguments of a
		// generic type are left out): the key is "crate::module::Type.field". The names of Rust have no ".", so the
		// check of the form below, which is for "path.Name", does not apply.
		typ = strings.TrimPrefix(strings.TrimPrefix(typ, "&"), "mut ")
		if i := strings.IndexByte(typ, '<'); i >= 0 {
			typ = typ[:i]
		}
		if strings.ContainsAny(typ, " {}()*[]&,;") || strings.HasPrefix(typ, "::") || strings.HasSuffix(typ, "::") {
			return ""
		}
		return typ + "." + field
	}
	if i := strings.IndexByte(typ, '['); i >= 0 {
		typ = typ[:i] // an instantiated type: the name of the generic type
	}
	// A named type has the form "path.Name"; the others (struct{...}, []T,
	// map[...]) are not.
	dot := strings.LastIndexByte(typ, '.')
	if dot <= 0 || strings.ContainsAny(typ, " {}()*") {
		return ""
	}
	return typ + "." + field
}

// posLess is the order in which the sites of a function are numbered, and so part of their IDs. It goes by the name
// that a //line directive gives (ir.Pos.OrderFile).
func posLess(a, b ir.Pos) bool {
	if a.OrderFile() != b.OrderFile() {
		return a.OrderFile() < b.OrderFile()
	}
	return a.Offset < b.Offset
}

func (res *Result) finishIR(fn *ir.Func, texts ir.Texts, raw []*Site) {
	sort.SliceStable(raw, func(i, j int) bool {
		if raw[i].irpos != raw[j].irpos {
			return posLess(raw[i].irpos, raw[j].irpos)
		}
		return raw[i].order < raw[j].order
	})
	raw = mergeSameSources(raw)
	body := fingerprint.Hash(texts.Body(fn.ID))
	// A site is told from the others by what it is and where it stands among the same things, and by nothing that
	// another rule may add: the sites of one call that two categories read are two sites, and a count that took both
	// would move the numbers of every site after them. The count is therefore taken for each category (and callee) apart,
	// and counts a place once.
	ordinals := map[string]int{}
	identical := map[string]int{}
	lastAt := map[string]ir.Pos{}
	lastIdAt := map[string]ir.Pos{}
	tied := map[string]int{}
	var form *irssa.Form
	for _, s := range raw {
		s.Position = s.irpos.Position()
		s.Snippet = texts.Snippet(s.irpos)
		expr := texts.Expr(s.irpos)
		exprHash := fingerprint.Hash(expr)

		// a sink of a function that a call is given is counted apart: the ordinals of the sites that the function had
		// do not move for it
		sym := s.Symbol
		if s.Given != nil {
			sym += "|given"
		}
		// nor for a site that only gives a note
		s.NoteOnly = s.Undecided()
		if s.NoteOnly {
			sym += "|undecided"
		}
		okey := s.Role + "|" + s.Kind + "|" + sym + "|" + s.Category + "|" + s.Callee + "|" + strings.Join(s.Labels, ",")
		if p, ok := lastAt[okey]; !ok || p != s.irpos {
			ordinals[okey]++
			lastAt[okey] = s.irpos
		}
		ord := ordinals[okey]
		ikey := okey + "|" + exprHash
		if p, ok := lastIdAt[ikey]; !ok || p != s.irpos {
			identical[ikey]++
			lastIdAt[ikey] = s.irpos
		}
		iord := identical[ikey]
		// sites of one kind at one place (the parameters that a source reads from one position, say) are told apart by
		// their order there
		tkey := ikey + "@" + itoa(s.irpos.Offset) + s.irpos.OrderFile()
		tie := tied[tkey]
		tied[tkey]++

		// (the names of the functions of the project say where it is: they are hashed without that)
		in, sym, callee := res.ProjectRoot.Relative(s.Func), res.ProjectRoot.Relative(sym), res.ProjectRoot.Relative(s.Callee)
		structural := fingerprint.Hash(in, s.Role, sym, s.Category, callee, strings.Join(s.Labels, ","), itoa(ord), itoa(tie))
		content := fingerprint.Hash(in, s.Role, sym, s.Category, callee, strings.Join(s.Labels, ","), exprHash, itoa(iord), itoa(tie))
		s.Fingerprint = map[string]string{
			fingerprint.Structural: structural,
			fingerprint.Content:    content,
			fingerprint.Expr:       exprHash,
			fingerprint.Body:       body,
		}
		s.ID = fingerprint.IDPrefix + content

		if s.Role == RoleSink && s.IR != nil && s.IR.Param < 0 && s.IR.Instr != ExitInstr {
			if form == nil {
				form, _ = irssa.Build(fn)
			}
			lit := form != nil && literalOnlyIR(form, s)
			s.LiteralOnly = &lit
		}
		res.Sites = append(res.Sites, s)
		res.ByID[s.ID] = s
		if s.IR.Param >= 0 {
			k := IRParam{fn.ID, s.IR.Param}
			res.ByIRParam[k] = append(res.ByIRParam[k], s)
		} else {
			k := IRInstr{fn.ID, s.IR.Block, s.IR.Instr}
			res.ByIRInstr[k] = append(res.ByIRInstr[k], s)
		}
	}
}

// literalOnlyIR is the L1 mark over the IR: every dangerous argument of the
// sink is a compile-time constant.
func literalOnlyIR(form *irssa.Form, s *Site) bool {
	at := s.IR
	in := form.Func.Blocks[at.Block].Instrs[at.Instr]
	if s.Kind == KindFieldWrite {
		return isConstantRef(form, form.Operand(at.Block, at.Instr, 1), 0)
	}
	if in.Op != ir.OpCall {
		return false
	}
	hasRecv, argStart, recvAt := false, 0, 0
	switch {
	case in.Callee.Kind == ir.CalleeDynamic || (in.Callee.Kind == ir.CalleeStatic && in.Callee.Recv):
		hasRecv, argStart = true, 1
	case in.Callee.Kind == ir.CalleeValue:
		argStart = 1
		for _, c := range in.Callee.ValueCands {
			if string(c.ID) == s.Callee && c.Recv && len(in.Args) > 1 {
				hasRecv, argStart, recvAt = true, 2, 1
			}
		}
	}
	if s.Given != nil {
		// the arguments of the function are what the call gives it: the operands that the call fills them with
		for i := range s.Sink {
			if s.Sink[i].HasParts() || s.Sink[i].WholeRecv() {
				return false
			}
		}
		checked := 0
		for _, with := range s.Given {
			for _, i := range sinkOperands(s.Sink, len(with)) {
				checked++
				if i < len(with) && with[i] >= 0 && !isConstantRef(form, form.Operand(at.Block, at.Instr, with[i]), 0) {
					return false
				}
			}
		}
		return checked > 0
	}
	base := argStart // where the operands of the call begin: after the function value that is called
	if hasRecv {
		base--
	}
	shape := CallShape{N: len(in.Args) - base, Dynamic: in.Callee.Kind == ir.CalleeDynamic, HasRecv: hasRecv}
	for i := range s.Sink {
		if s.Sink[i].HasParts() {
			return false // a part of a value is not told apart from a constant here: not literal only
		}
	}
	var checked int
	for _, i := range operandsOf(s.Sink, shape, sinkOperands) {
		checked++
		if !isConstantRef(form, form.Operand(at.Block, at.Instr, base+i), 0) {
			return false
		}
	}
	for _, sk := range s.Sink {
		if sk.WholeRecv() {
			checked++
			if !hasRecv || !isConstantRef(form, form.Operand(at.Block, at.Instr, recvAt), 0) {
				return false
			}
		}
	}
	return checked > 0
}

// isConstantRef reports whether a value is a compile-time constant, possibly
// converted, or a slice literal made only of constants (as the variadic
// arguments are passed). It is gossa.IsConstant over the IR.
func isConstantRef(form *irssa.Form, r irssa.Ref, depth int) bool {
	if depth > 8 {
		return false
	}
	switch r.Kind {
	case irssa.RefZero:
		// The zero value of a variable: a constant (go/ssa makes it one).
		return true
	case irssa.RefInstr:
	default:
		return false
	}
	f := form.Func
	in := f.Blocks[r.Block].Instrs[r.Index]
	switch in.Op {
	case ir.OpConst:
		return true
	case ir.OpConvert:
		return isConstantRef(form, form.Operand(r.Block, r.Index, 0), depth+1)
	case ir.OpBinop:
		return isConstantRef(form, form.Operand(r.Block, r.Index, 0), depth+1) &&
			isConstantRef(form, form.Operand(r.Block, r.Index, 1), depth+1)
	case ir.OpCopy:
		if !in.View {
			return false
		}
		base := form.Operand(r.Block, r.Index, 0)
		if base.Kind != irssa.RefInstr || f.Blocks[base.Block].Instrs[base.Index].Op != ir.OpAlloc {
			return false
		}
		alloc := f.Blocks[base.Block].Instrs[base.Index].Dsts[0]
		for bi, b := range f.Blocks {
			for ii, u := range b.Instrs {
				for k, a := range u.Args {
					if a != alloc {
						continue
					}
					switch {
					case u.Op == ir.OpCopy && u.View:
					case u.Op == ir.OpIndexStore && k == 0:
						if !isConstantRef(form, form.Operand(bi, ii, 2), depth+1) {
							return false
						}
					default:
						return false
					}
				}
			}
			for _, a := range b.Term.Values {
				if a == alloc {
					return false
				}
			}
		}
		return true
	}
	return false
}

// sinksAt keeps the sinks whose condition on the type of an argument holds at
// this call. hasRecv says that the first of in.Args is the receiver: when_arg_type counts the arguments
// from the arg0 of the row (Arg0), as args does, and recv: true is the condition on the receiver.
func sinksAt(fn *ir.Func, in ir.Instr, hasRecv bool, sinks []model.Sink, canon ir.TypeCanon, known namedNames, entries *entryEnv, at *IRRef, syms ...string) []model.Sink {
	out, _ := sinksAndTaken(fn, in, hasRecv, sinks, canon, known, entries, at, syms...)
	return out
}

// sinksAndTaken is sinksAt, with the sinks that a condition (`not_when`, `only_when`) took away.
func sinksAndTaken(fn *ir.Func, in ir.Instr, hasRecv bool, sinks []model.Sink, canon ir.TypeCanon, known namedNames, entries *entryEnv, at *IRRef, syms ...string) (out []model.Sink, taken []takenSink) {
	var suppressed []suppressedSink
	for _, s := range sinks {
		// A sink whose names the call does not pass is none, so a condition has nothing to take away from it.
		first := Arg0(in.Callee.Kind == ir.CalleeDynamic, hasRecv, s.SelfFirst)
		rs, ok := resolveNamed(s, in, first, known, syms)
		if !ok {
			continue
		}
		if c := s.WhenArgType; c != nil {
			var held argType
			switch c.Of {
			case model.CondVararg:
				held = entries.varargType(fn, at, in, c, canon)
			default:
				pos := c.Arg + first
				if c.Of == model.CondRecv {
					pos = 0
					if !hasRecv {
						continue
					}
				}
				if pos < 0 || pos >= len(in.Args) {
					continue
				}
				held = entries.argType(fn, at, in.Args[pos], c, canon)
			}
			switch held {
			case argOther:
				continue
			case argUndecided:
				rs.UndecidedArg = true
			}
		}
		// where the type of an argument is not decided, it is not known that the row speaks of the call at all
		take := func(read bool) { taken = append(taken, takenSink{rs, read && !rs.UndecidedArg}) }
		if c := s.Unless.ArgEntry; c != nil && entries.holds(fn, in, first, c) {
			suppressed = append(suppressed, suppressedSink{rs, "arg_entry"})
			take(true)
			continue
		}
		if c := s.Unless.ArgValue; c != nil && entries.argValueHolds(fn, in, first, c) {
			suppressed = append(suppressed, suppressedSink{rs, "arg_value"})
			take(true)
			continue
		}
		if c := s.Unless.HeaderSet; c != nil {
			read := entries.headerSetHolds(fn, in, hasRecv, first, c, s.WhenArgType, canon)
			if read == headerSet {
				suppressed = append(suppressed, suppressedSink{rs, "header_set"})
				take(true)
				continue
			}
			rs.HeaderUnread = read == headerUnread
		}
		// A fact of `only_when` that does not hold may be one that was not read: only a constant that was read and is
		// not in the list says that the call is safe.
		if c := s.Only.ArgEntry; c != nil && !entries.holds(fn, in, first, c) {
			take(false)
			continue
		}
		if c := s.Only.ArgValue; c != nil && !entries.argValueHolds(fn, in, first, c) {
			take(argValueRead(fn, in, first, c))
			continue
		}
		if c := s.Only.HeaderSet; c != nil && entries.headerSetHolds(fn, in, hasRecv, first, c, s.WhenArgType, canon) != headerSet {
			// where the callers say what the writer is, they say what header it has too (keepHeaders)
			if !rs.UndecidedArg || s.WhenArgType.Of == model.CondVararg {
				take(false)
				continue
			}
			rs.CallerMustSetHeader = true
		}
		if entries.fixedHostHolds(fn, in, at, first, rs) {
			suppressed = append(suppressed, suppressedSink{rs, "fixed_url_host"})
			continue
		}
		out = append(out, rs)
	}
	entries.settle(fn, at, in, CallShape{N: len(in.Args), Dynamic: in.Callee.Kind == ir.CalleeDynamic, HasRecv: hasRecv}, out, suppressed)
	return out, taken
}

// byCategory splits the sinks of a call by category: a symbol that has rows of several categories has a site for each (the
// rows of one category are one site). A row that reads the same operands as one of an earlier category is not a sink of
// its own (a project row for a symbol that a built-in row already names is the same sink, reported under the first
// category, as it always was): its category does not make a second finding of the same flow. Two sinks that read the
// whole call because no call has their names (NamedUnresolved) are not the same operands when the names and the sources
// that they take differ: one finding would give a category a source that its rule does not take. The order of first
// appearance.
func byCategory(call CallShape, sinks []model.Sink) [][]model.Sink {
	var out [][]model.Sink
next:
	for _, s := range sinks {
		for i := range out {
			if out[i][0].Category == s.Category {
				out[i] = append(out[i], s)
				continue next
			}
		}
		for i := range out {
			for _, o := range out[i] {
				if call.sameArg0(o, s) && o.Recv == s.Recv && o.Field == s.Field && reflect.DeepEqual(o.Args, s.Args) && reflect.DeepEqual(o.Named, s.Named) &&
					reflect.DeepEqual(o.Parts, s.Parts) && reflect.DeepEqual(o.Varargs, s.Varargs) && reflect.DeepEqual(o.WhenArgType, s.WhenArgType) && sameConditions(o, s) &&
					(slices.Equal(o.Accepts, s.Accepts) || slices.Equal(o.NamedUnresolved, s.NamedUnresolved)) {
					out[i] = append(out[i], s)
					continue next
				}
			}
		}
		out = append(out, []model.Sink{s})
	}
	return out
}

// namedNames are the names of the named parameters that the calls of the program carry, by the symbol of the callee. It
// holds only the symbols that a sink with a `named` names.
type namedNames map[string]map[string]bool

// namedKnown collects the names of the calls to the symbols that a sink names by `named`: a name that
// no call of the symbol has is a misspelling, and the sink says so instead of being quiet. It reads the program only
// when a rule has `named`.
func namedKnown(irsrc ir.Source, rules *model.Rules) namedNames {
	want := map[string]bool{}
	for sym, sinks := range rules.Sinks {
		for _, s := range sinks {
			if len(s.Named) > 0 {
				want[sym] = true
			}
			for _, p := range s.Parts {
				if p.Named != "" {
					want[sym] = true
				}
			}
		}
	}
	if len(want) == 0 {
		return nil
	}
	out := namedNames{}
	note := func(sym string, names []string) {
		if !want[sym] {
			return
		}
		if out[sym] == nil {
			out[sym] = map[string]bool{}
		}
		for _, n := range names {
			if n != "" {
				out[sym][n] = true
			}
		}
	}
	// only the functions that have a call with names are read
	ir.WalkMarked(irsrc, ir.MarkArgNames, func(_ ir.Ref, fn *ir.Func) {
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpCall || in.Callee == nil || len(in.ArgNames) == 0 {
					continue
				}
				note(in.Callee.Symbol, in.ArgNames)
				for _, id := range in.Callee.Candidates {
					if h, ok := ir.HeadOf(irsrc, id); ok {
						note(h.Symbol, in.ArgNames)
					}
				}
			}
		}
	})
	return out
}

// resolveNamed turns the names of a sink into the positions of this call (the arguments after the receiver). A name
// that the call does not pass has no argument: it adds none, and a sink with nothing left is not a site. A name that no
// call of the symbol in the program has (known) makes the sink read the whole call, with NamedUnresolved to say why.
func resolveNamed(s model.Sink, in ir.Instr, off int, known namedNames, syms []string) (model.Sink, bool) {
	named := len(s.Named) > 0
	for _, p := range s.Parts {
		named = named || p.Named != ""
	}
	if !named {
		return s, true
	}
	at := func(name string) (int, bool) {
		for i, n := range in.ArgNames {
			if n == name && i >= off {
				return i - off, true
			}
		}
		return 0, false
	}
	seen := func(name string) bool {
		for _, sym := range syms {
			if known[sym][name] {
				return true
			}
		}
		return false
	}
	var unresolved []string
	pos := func(name string) (int, bool) {
		i, ok := at(name)
		if !ok && !seen(name) {
			unresolved = append(unresolved, name)
		}
		return i, ok
	}
	cp := s
	cp.Named, cp.Args, cp.Parts = nil, append([]int(nil), s.Args...), nil
	names := s.Named
	if s.Field != "" && len(names) == 1 { // the short form: its one position is the part
		if i, ok := pos(names[0]); ok {
			cp.Parts = []model.SinkPart{{Arg: &i, Field: s.Field}}
		}
		cp.Field, names = "", nil
	}
	for _, n := range names {
		if i, ok := pos(n); ok {
			cp.Args = append(cp.Args, i)
		}
	}
	for _, p := range s.Parts {
		if p.Named == "" {
			cp.Parts = append(cp.Parts, p)
			continue
		}
		if i, ok := pos(p.Named); ok {
			cp.Parts = append(cp.Parts, model.SinkPart{Arg: &i, Field: p.Field})
		}
	}
	if len(unresolved) > 0 {
		cp.NamedUnresolved = unresolved
		cp.Args, cp.Parts, cp.Field = nil, nil, ""
		return cp, true
	}
	if len(cp.Args) == 0 && len(cp.Parts) == 0 {
		if !s.Recv {
			return cp, false
		}
		cp.Args = model.NoArgs() // only the receiver
	}
	return cp, true
}

// uncovered are the sinks of an implementation that no sink of the interface method (own) says the same of: the same
// operands, the same part of the value, the same category and labels.
func uncovered(call CallShape, sinks, own []model.Sink) []model.Sink {
	if len(own) == 0 {
		return sinks
	}
	var out []model.Sink
next:
	for _, s := range sinks {
		for _, o := range own {
			if call.sameArg0(o, s) && o.Category == s.Category && o.Recv == s.Recv && o.Field == s.Field && o.UndecidedArg == s.UndecidedArg && o.HeaderUnread == s.HeaderUnread && o.CallerMustSetHeader == s.CallerMustSetHeader && reflect.DeepEqual(o.WhenArgType, s.WhenArgType) &&
				sameConditions(o, s) &&
				reflect.DeepEqual(o.Args, s.Args) && reflect.DeepEqual(o.Accepts, s.Accepts) && reflect.DeepEqual(o.Parts, s.Parts) && reflect.DeepEqual(o.Varargs, s.Varargs) {
				continue next
			}
		}
		out = append(out, s)
	}
	return out
}

// hasFuncOperand says that an operand of the call is a function (a value of the class func).
func hasFuncOperand(fn *ir.Func, in ir.Instr) bool {
	for _, a := range in.Args {
		if int(a) < len(fn.Locals) && fn.Locals[a].Class == ir.ClassFunc {
			return true
		}
	}
	return false
}

// rowCall is a call of a function that may call a function it is given.
type rowCall struct {
	at  *IRRef
	in  ir.Instr
	sym string
}

// givenCall is a function that a call is given and calls: the place of it among the operands, and the ways that the
// call fills its parameters (Site.Given).
type givenCall struct {
	fn   int
	alts [][]int
	// ret is where the row sends the result of the function (a selector; "" when it sends none)
	ret string
	// anyOf: alts has one entry, the operands of which any one fills every parameter (a function that is not read)
	anyOf bool
}

// givenSinks are the sink sites of a call that is given a function that it calls (a row of calls of the model, or what
// the engine takes for a function that has no row: a package whose body is not read, a function without body and model)
// when the function given is one that the rules declare a sink: a function named as a value, not one written at the
// call. The site is at the call, and the positions of the sink are the parameters of the function, filled as the call
// fills them. A call that has a site of the same sink at the same place already (the call of the function value that
// an extractor writes) has no second one. The rows are the ones that taint/callrows.go applies (model.Rules.CallRowsOf,
// CallRow.FnOperand, CallRow.WithOperands); for a function without a row, replaced and noModel say what
// taint/bodyreplaced.go and taint/unmodeledcb.go say.
func givenSinks(irsrc ir.Source, fn *ir.Func, rc rowCall, rules *model.Rules, canon ir.TypeCanon, known namedNames, entries *entryEnv, have []*Site) []*Site {
	in := rc.in
	hasRecv := in.Callee.Kind == ir.CalleeDynamic || (in.Callee.Kind == ir.CalleeStatic && in.Callee.Recv)
	off := 0
	if hasRecv {
		off = 1
	}
	var form *irssa.Form
	functionAt := func(i int) ir.FuncID {
		if i < 0 || i >= len(in.Args) {
			return ""
		}
		if form == nil {
			if form, _ = irssa.Build(fn); form == nil {
				return ""
			}
		}
		id, _ := functionOf(form, form.Operand(rc.at.Block, rc.at.Instr, i), 0, nil)
		return id
	}
	var calls []givenCall
	if rows := rules.CallRowsOf(rc.sym); len(rows) > 0 {
		for _, r := range rows {
			row := r.Row()
			calls = append(calls, givenCall{fn: row.FnOperand(hasRecv), alts: [][]int{row.WithOperands(hasRecv)}, ret: row.Ret})
		}
	} else if replacedCall(irsrc, in, rc.sym, rules) {
		// each function value that is given is called with the receiver and the other arguments, in order
		for i := off; i < len(in.Args); i++ {
			with := make([]int, 0, len(in.Args))
			if hasRecv {
				with = append(with, 0)
			}
			for j := off; j < len(in.Args); j++ {
				if j != i {
					with = append(with, j)
				}
			}
			calls = append(calls, givenCall{fn: i, alts: [][]int{with}})
		}
	} else if noModelCall(irsrc, fn, in, rc.sym, rules) {
		// each function value that is given is called, with any one of the other operands in every parameter
		for i := off; i < len(in.Args); i++ {
			var others []int
			for j := off; j < len(in.Args); j++ {
				if j != i {
					others = append(others, j)
				}
			}
			if hasRecv {
				others = append(others, 0)
			}
			calls = append(calls, givenCall{fn: i, alts: [][]int{others}, anyOf: true})
		}
	}
	var out []*Site
	for _, c := range calls {
		id := functionAt(c.fn)
		if id == "" {
			continue
		}
		csym := string(id)
		if h, ok := ir.HeadOf(irsrc, id); ok && h.Symbol != "" {
			csym = h.Symbol
		}
		out = append(out, givenSources(rules, in, rc, c, csym, id, have, out)...)
		if len(rules.Sinks[csym]) == 0 || len(c.alts[0]) == 0 {
			continue
		}
		alts := c.alts
		if c.anyOf {
			alts = anyOperand(c.alts[0], paramsRead(rules.Sinks[csym], len(c.alts[0])))
		}
		var given [][]int
		for _, with := range alts {
			with = append([]int(nil), with...)
			for k, o := range with {
				if o < 0 || o >= len(in.Args) {
					with[k] = -1
				}
			}
			given = append(given, with)
		}
		if len(given) == 0 {
			continue
		}
		vin := in
		vin.ArgNames = nil
		vin.Args = make([]ir.LocalID, len(given[0]))
		for k, o := range given[0] {
			vin.Args[k] = in.Args[c.fn]
			if o >= 0 {
				vin.Args[k] = in.Args[o]
			}
		}
		for _, sinks := range byCategory(CallShape{}, sinksAt(fn, vin, false, rules.Sinks[csym], canon, known, entries, rc.at, csym)) {
			dup := false
			for _, h := range append(append([]*Site(nil), have...), out...) {
				dup = dup || (h.Role == RoleSink && h.Symbol == csym && h.irpos == in.Pos && h.Category == sinks[0].Category)
			}
			if dup {
				continue
			}
			out = append(out, &Site{Role: RoleSink, Kind: "call", Symbol: csym, Category: sinks[0].Category, Categories: categoriesOf(sinks), Labels: acceptsOf(sinks), IR: rc.at, Sink: sinks, irpos: in.Pos, Callee: string(id), Given: given})
		}
	}
	return out
}

// givenSources are the source sites of a call that is given a function that the rules declare a source, when the row of
// calls sends the result of the function to the result of the call (or an operand): the site is at the call, and what
// the function returns is put where the row sends it (Site.RetTo). A call that has a site of the same source at the same
// place already has no second one. (The call of the function value that the Dart extractor writes for `map` and `then` has a
// source site of its own at the same place, and puts what the function returns nowhere: it is not the same site.)
func givenSources(rules *model.Rules, in ir.Instr, rc rowCall, c givenCall, csym string, id ir.FuncID, have, out []*Site) []*Site {
	if c.ret == "" || c.anyOf {
		return nil
	}
	var srcs []model.Source
	for _, src := range rules.CallSources[csym] {
		if len(src.Out) == 0 {
			srcs = append(srcs, src)
		}
	}
	if len(srcs) == 0 {
		return nil
	}
	for _, h := range append(append([]*Site(nil), have...), out...) {
		if h.Role == RoleSource && h.Symbol == csym && h.irpos == in.Pos && h.Given != nil && h.RetTo == c.ret {
			return nil
		}
	}
	return []*Site{{Role: RoleSource, Kind: model.KindCallResult, Symbol: csym, Labels: labelsOf(srcs), IR: rc.at, Src: srcs, irpos: in.Pos, Callee: string(id), Given: c.alts, RetTo: c.ret}}
}

// paramsRead is how many parameters a function is read at by its sinks (the positions they name; all of n when one names none).
func paramsRead(sinks []model.Sink, n int) int {
	k := 1
	for _, s := range sinks {
		if len(s.Args) == 0 && len(s.Parts) == 0 || !s.Varargs.Empty() {
			return max(n, k) // the variadic elements are the last parameter
		}
		for _, a := range s.Args {
			k = max(k, a+1)
		}
		for _, p := range s.Parts {
			if p.Arg != nil {
				k = max(k, *p.Arg+1)
			}
		}
	}
	return k
}

// anyOperand are the ways that any one of the operands fills every one of n parameters.
func anyOperand(operands []int, n int) [][]int {
	var out [][]int
	for _, o := range operands {
		with := make([]int, n)
		for k := range with {
			with[k] = o
		}
		out = append(out, with)
	}
	return out
}

// replacedCall says that the call is of a function of a package or type that the rules declare read-through-the-model
// (it has no body in the program: bodyreplaced.go) and whose model has no row of calls.
func replacedCall(irsrc ir.Source, in ir.Instr, sym string, rules *model.Rules) bool {
	dynamic := in.Callee.Kind == ir.CalleeDynamic
	direct := in.Callee.Kind == ir.CalleeStatic && in.Callee.Func != "" && string(in.Callee.Func) != sym
	ids := in.Callee.Candidates
	if direct {
		ids = []ir.FuncID{in.Callee.Func}
	}
	if !rules.HasDeclared() || rules.SaysCalls(sym, dynamic || direct, ids, func(id ir.FuncID) bool { return hasBody(irsrc, id, rules) }) {
		return false
	}
	id := string(in.Callee.Func)
	if in.Callee.Kind != ir.CalleeStatic || id == "" {
		id = sym
	}
	if id == "" {
		return false
	}
	if hasBody(irsrc, ir.FuncID(id), rules) {
		return false
	}
	return rules.ReplacedBy(id, sym) != ""
}

// hasBody reports whether the program has a body for the function that the rules do not leave out.
func hasBody(irsrc ir.Source, id ir.FuncID, rules *model.Rules) bool {
	_, ok := ir.HeadOf(irsrc, id)
	return ok && !rules.LeftOut(string(id))
}

// noModelCall says that the call is of a function that has no body in the program and no model (unmodeledcb.go: a
// function of the standard library, or of a dependency that is not read), and that stays an unmodeled call. fn holds the call.
func noModelCall(irsrc ir.Source, fn *ir.Func, in ir.Instr, sym string, rules *model.Rules) bool {
	c := in.Callee
	if c.FFI || sym == "" || rules.HasModel(sym) || len(rules.CallSources[sym]) > 0 {
		return false
	}
	if c.Kind == ir.CalleeStatic && c.Func == "" && strings.HasPrefix(sym, "builtin.") {
		return false
	}
	if c.Kind != ir.CalleeStatic || c.Func == "" {
		if c.Kind != ir.CalleeDynamic {
			return false
		}
		if len(c.Candidates) == 0 {
			return true
		}
		var recv ir.TypeID
		if len(in.Args) > 0 && int(in.Args[0]) < len(fn.Locals) {
			recv = fn.Locals[in.Args[0]].Type
		}
		bare := func(id ir.FuncID) bool { return !hasBody(irsrc, id, rules) }
		return ir.MayRunSDKImpl(sym, recv) && !slices.ContainsFunc(c.Candidates, bare)
	}
	id := string(c.Func)
	if _, ok := irsrc.Lookup(c.Func); ok {
		return false
	}
	if strings.HasPrefix(id, "C.") || strings.Contains(id, "._Cfunc_") || strings.Contains(id, "._Cgo_") ||
		strings.HasPrefix(sym, "reflect.") || strings.HasPrefix(sym, "(reflect.") || strings.HasPrefix(sym, "(*reflect.") {
		return false
	}
	for _, f := range irsrc.Header().FnSkipped {
		if f.Func == id || f.Func == sym {
			return false
		}
	}
	return rules.ReplacedBy(id, sym) == ""
}

// mergeSameSources makes one site of the source sites that two rows of rules made at one place with one kind, symbol and
// labels (two rules that name one type under two spellings): they cannot be told apart, so an ID would be given to
// either by the order they were made in, which a finding does not keep. The site has the rows of both. raw is in order.
func mergeSameSources(raw []*Site) []*Site {
	out := raw[:0:0]
	for _, s := range raw {
		if s.Role == RoleSource && s.Kind == model.KindParamType && len(out) > 0 {
			if p := out[len(out)-1]; p.Role == s.Role && p.Kind == s.Kind && p.irpos == s.irpos && p.Symbol == s.Symbol &&
				strings.Join(p.Labels, ",") == strings.Join(s.Labels, ",") && *p.IR == *s.IR {
				p.Src = append(p.Src[:len(p.Src):len(p.Src)], s.Src...)
				continue
			}
		}
		out = append(out, s)
	}
	return out
}
