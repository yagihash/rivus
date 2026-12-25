package taint

import (
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// A StreamController made with `sync: true` calls its listeners in the call of add, not later, so the call graph gives the add
// an edge of the flow layer to the callback of listen (SyncListenEdges). The listen has no call edge: it registers the callback (a ref), it does not call it. It is made only where the code says it: the controller is made in the
// same function as the listen and the add (the value of its constructor is what the receivers of both refer to), `sync` is the
// literal true and no onListen, onCancel, onPause or onResume is given (their callbacks change the order), the callback of each listen
// is one to four known functions (a controller whose listens give more than four in all gives its add no edge, and the add says that what it calls was not followed), no pause is called and no onData is set on the subscription that listen gives (add does not
// call a paused listener, and onData replaces the callback), and the listen can be followed by the add in the function (an add
// before the listen is run later, or not at all). Anything else gives the add no edge (a graph without the flow layer says the add was not
// followed; one with it, that it has no callee).
//
// cancel is not looked at: it is nearly always called after the adds, and the edge says that the callee may be called, so an
// edge that a cancel before the add would make false is the over side, like the edge at the listen was.
//
// The subscription of a pause or onData is found only when it is the value of the listen (through copies). One that went
// through a phi, a field or another function is not tied to its controller, so the edge stays at the add (the over side); a
// pause on such a subscription also turns every controller held in a field off.
//
// The edges are made by the taint analysis, so `rivus index` without -flow has no edge of the callback (the add says it was not
// followed), and `analyze -db` has the add's edge, of kind context.

// Which functions are the parts of this (the constructors of a controller, add, listen, pause, onData) and the names of the
// arguments that say `sync` and change the order are rows of `roles:` of the models (model.RoleRow); this file holds only the
// analysis, which reads them by role. Without the models of Dart there are no roles, so no edges.

type streamCtl struct {
	mu      sync.Mutex
	listens map[*sg.Instr][]string // the call of listen -> its callbacks
	adds    map[*sg.Instr]bool
	subs    map[*sg.Value]bool // the values that the calls of listen give (the subscriptions)
}

// noteStreamCall records a call of listen or add of a controller that is made in the function. It is called in every pass of
// the analysis, and what it records is never taken back, so it is made only for a receiver that is already the one controller:
// a call result (a callee whose summary is not final yet) is a location of its own in s.locs, so a receiver that a later pass
// may grow does not give a key in an earlier one (testdata/dart/cases/synclisten_grow pins this).
func (s *state) noteStreamCall(cc *callCtx) {
	if cc.recv == nil || !s.isRole(cc.sym, model.RoleStreamListen, model.RoleControllerAdd) || s.inDep() {
		return
	}
	var key any = s.controllerOf(cc.recv)
	if key.(*sg.Value) == nil {
		fk := s.fieldKeyOf(cc.recv)
		if fk == "" {
			return
		}
		key = fk
	}
	v, _ := s.eng.streamCtl.LoadOrStore(key, &streamCtl{listens: map[*sg.Instr][]string{}, adds: map[*sg.Instr]bool{}, subs: map[*sg.Value]bool{}})
	rec := v.(*streamCtl)
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if s.eng.rules.IsRole(cc.sym, model.RoleControllerAdd) {
		rec.adds[cc.in] = true
		return
	}
	for _, r := range cc.roots {
		if r.V != nil {
			rec.subs[throughCopies(r.V)] = true
		}
	}
	if len(cc.args) == 0 {
		return
	}
	cs, ok := s.eng.callbacksOf(cc.args[0])
	if !ok {
		return
	}
	ids := make([]string, 0, len(cs))
	for _, c := range cs {
		ids = append(ids, c.ID)
	}
	rec.listens[cc.in] = ids
}

// notePause records a call of pause or onData on a subscription: add does not call the listener of a paused subscription, and
// onData replaces the callback, so the controller of the listen that made it is not read to be sync. They are not modelled, so
// this is called for every call.
func (s *state) notePause(cc *callCtx) {
	if !s.isRole(cc.sym, model.RoleSubscriptionPause, model.RoleSubscriptionReplace) || s.inDep() {
		return
	}
	if cc.recv == nil {
		s.eng.anyPause.Store(true)
		return
	}
	sub := throughCopies(cc.recv)
	s.eng.pausedSubs.Store(sub, true)
	if sub.Instr == nil || sub.Instr.Op != ir.OpCall || sub.Instr.Callee == nil || !s.eng.rules.IsRole(sub.Instr.Callee.Symbol, model.RoleStreamListen) {
		// a subscription that was not made by a listen of this function (a field, a parameter): which controller it belongs to is not known
		s.eng.anyPause.Store(true)
	}
}

// controllerOf is the value of the constructor of the one controller that v refers to, when it is made in this function and is
// read to be sync; nil otherwise (a parameter, a field, the result of another call, or more than one controller).
func (s *state) controllerOf(v *sg.Value) *sg.Value {
	var ctl *sg.Value
	for _, l := range s.locs(v) {
		r := l.Root.V
		if r == nil || l.Path != "" || r.Instr == nil || r.Instr.Callee == nil || r.Func != s.fn {
			continue
		}
		if !s.eng.rules.IsRole(r.Instr.Callee.Symbol, model.RoleControllerNew) {
			continue
		}
		if ctl != nil && ctl != r {
			return nil
		}
		ctl = r
	}
	if ctl == nil || !s.eng.syncController(ctl.Instr) {
		return nil
	}
	return ctl
}

// syncController says that the call makes a controller whose listeners are called in add: `sync` is the literal true, and
// the callbacks that change the order are not given.
func (e *Engine) syncController(in *sg.Instr) bool {
	row, ok := e.rules.RoleOf(in.Callee.Symbol)
	if !ok || row.Role != model.RoleControllerNew || len(in.ArgNames) == 0 || len(in.ArgNames) != len(in.Args) {
		return false
	}
	sync := false
	for i, name := range in.ArgNames {
		a := in.Args[i]
		switch {
		case name == row.SyncArg:
			sync = a != nil && a.Kind == sg.KConst && a.Const != nil && a.Const.Kind == ir.ConstBool && a.Const.Value == "true"
		case slices.Contains(row.OrderArgs, name):
			if a == nil || a.Kind != sg.KConst || (a.Const != nil && a.Const.Kind != ir.ConstNil) {
				return false
			}
		}
	}
	return sync
}

// SyncListenEdges are, after Run, the calls of add of a sync controller with the functions that they call (sorted). unordered are the adds that may call more than the edges say:
// those of a controller held in a field, whose listen is in another method (whether the listen comes before the add is not known), and those of a controller whose listens give more than
// maxCallbacks functions in all, which get no edge. A listen whose callback alone may be more than maxCallbacks functions is not recorded, and is not among them.
func (e *Engine) SyncListenEdges() (adds map[*sg.Instr][]string, unordered map[*sg.Instr]bool) {
	unordered = map[*sg.Instr]bool{}
	adds = map[*sg.Instr][]string{}
	e.streamCtl.Range(func(k, v any) bool {
		rec := v.(*streamCtl)
		rec.mu.Lock()
		defer rec.mu.Unlock()
		for sub := range rec.subs {
			if _, paused := e.pausedSubs.Load(sub); paused {
				return true
			}
		}
		fieldCtl := false
		if _, ok := k.(string); ok {
			// a controller held in a field: it is read when every store of the field makes a sync controller, and no
			// subscription is paused anywhere (the subscription may be kept in another field)
			if e.anyPause.Load() || !e.fieldSync()[k.(string)] {
				return true
			}
			fieldCtl = true
		}
		for add := range rec.adds {
			set := map[string]bool{}
			for l, ids := range rec.listens {
				// the order of the listen and the add in different methods is not known: the edge is made, and says so
				if !fieldCtl && !reaches(l, add) {
					continue
				}
				for _, id := range ids {
					set[id] = true
				}
			}
			if len(set) == 0 {
				continue
			}
			if len(set) > maxCallbacks {
				// too many to name: no edge, and the add says that what it calls was not followed (as a listen in another
				// method does), not that it calls nothing
				adds[add] = nil
				unordered[add] = true
				continue
			}
			ids := make([]string, 0, len(set))
			for id := range set {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			adds[add] = ids
			if fieldCtl {
				unordered[add] = true
			}
		}
		return true
	})
	return adds, unordered
}

// reaches says that the control flow can go from the call a to the call b in their function (b after a in the block, or in a
// block that follows it, the block of a again by a loop).
func reaches(a, b *sg.Instr) bool {
	if a.Block == nil || b.Block == nil || a.Block.Func != b.Block.Func {
		return false
	}
	if a.Block == b.Block && a.Index < b.Index {
		return true
	}
	seen := map[*sg.Block]bool{}
	work := append([]*sg.Block(nil), a.Block.Succs...)
	for len(work) > 0 {
		blk := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[blk] {
			continue
		}
		seen[blk] = true
		if blk == b.Block {
			return true
		}
		work = append(work, blk.Succs...)
	}
	return false
}

// fieldClassOf is the type that stands for the family of classes that t is in: the classes joined by extends, implements and
// with (up or down, the SDK's types left out, as every class has them), the least id of the family. A subclass may store a
// controller in a field that its base class declares, and the listen and the add may be typed as either, so the key of a field
// is made of the family, not of the type of the receiver. Two classes of a family that each declare a field of the same name
// share a key too: that only turns a controller off (every store of the key must be sync), the side that keeps the edge at the
// listen.
func (e *Engine) fieldClassOf(t string) string {
	e.fieldClassOnce.Do(func() {
		adj := map[string][]string{}
		if e.prog != nil && e.prog.IR != nil {
			for _, ti := range e.prog.IR.Types {
				for _, sup := range ti.Supers {
					if !strings.HasPrefix(string(sup), "dart:") {
						adj[string(ti.ID)] = append(adj[string(ti.ID)], string(sup))
						adj[string(sup)] = append(adj[string(sup)], string(ti.ID))
					}
				}
			}
		}
		e.fieldClassMap = map[string]string{}
		for id := range adj {
			if _, done := e.fieldClassMap[id]; done {
				continue
			}
			fam := reach(id, adj)
			least := id
			for x := range fam {
				least = min(least, x)
			}
			for x := range fam {
				e.fieldClassMap[x] = least
			}
		}
	})
	if c, ok := e.fieldClassMap[t]; ok {
		return c
	}
	return t
}

// fieldKeyOf is the key of the field that the controller v is read from, "<class that stands for the type of the object>\x00<field>"
// (fieldClassOf: the types that share the field give one class): the same in every method of the class and of its subclasses,
// so a listen in one method and an add in another meet. "" when v is not one field of one object that a
// parameter or an allocation stands for.
func (s *state) fieldKeyOf(v *sg.Value) string {
	key := ""
	for _, l := range s.locs(v) {
		r := l.Root.V
		field := strings.TrimPrefix(l.Path, "/")
		if field == "" || r == nil || r.Type == "" || strings.ContainsAny(field, "/.*[]~") {
			continue
		}
		if r.Instr != nil && r.Instr.Op != ir.OpAlloc {
			continue
		}
		k := s.eng.fieldClassOf(string(r.Type)) + "\x00" + field
		if key != "" && key != k {
			return ""
		}
		key = k
	}
	return key
}

// fieldSync says, for each field key, that the controller of the field is read to be sync: the field is stored at least once
// in the project, and every store gives the value of a constructor of a sync controller (a store of anything else, a parameter
// or another call, makes it not read). It is made once, after Run.
func (e *Engine) fieldSync() map[string]bool {
	e.fieldSyncOnce.Do(func() {
		e.fieldSyncMap = map[string]bool{}
		for _, f := range e.prog.Funcs {
			if f.Dep {
				continue
			}
			for _, b := range f.Blocks {
				for _, in := range b.Instrs {
					if in.Op != ir.OpFieldStore || len(in.Args) != 2 || in.IR == nil || in.Args[0] == nil || in.Args[0].Type == "" {
						continue
					}
					k := e.fieldClassOf(string(in.Args[0].Type)) + "\x00" + in.IR.Field
					ok := false
					if v := in.Args[1]; v != nil {
						if c := throughCopies(v); c.Instr != nil && c.Instr.Op == ir.OpCall && c.Instr.Callee != nil {
							ok = e.syncController(c.Instr)
						}
					}
					if prev, seen := e.fieldSyncMap[k]; !seen {
						e.fieldSyncMap[k] = ok
					} else {
						e.fieldSyncMap[k] = prev && ok
					}
				}
			}
		}
	})
	return e.fieldSyncMap
}

// isRole says that the symbol plays one of the roles.
func (s *state) isRole(sym string, roles ...string) bool {
	row, ok := s.eng.rules.RoleOf(sym)
	return ok && slices.Contains(roles, row.Role)
}
