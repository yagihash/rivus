package taint

import (
	"sort"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A StreamController made with `sync: true` calls its listeners in the call of add, not later, so the call graph puts the edge to
// the callback of listen at the add (SyncListenEdges). It is made only where the code says it: the controller is made in the
// same function as the listen and the add (the value of its constructor is what the receivers of both refer to), `sync` is the
// literal true and no onListen, onCancel, onPause or onResume is given (their callbacks change the order), the callback of listen
// is one to four known functions, no pause is called on the subscription that listen gives (add does not call a paused
// listener), and the listen can be followed by the add in the function (an add before the listen is run
// later, or not at all). Anything else keeps the edge at the listen, and the add says it has no callee, as before.

const (
	streamControllerNew       = "dart:async#StreamController.new"
	streamControllerBroadcast = "dart:async#StreamController.broadcast"
	streamControllerAdd       = "dart:async#StreamController.add"
	streamListen              = "dart:async#Stream.listen"
	subscriptionPause         = "dart:async#StreamSubscription.pause"
)

type streamCtl struct {
	mu      sync.Mutex
	listens map[*sg.Instr][]string // the call of listen -> its callbacks
	adds    map[*sg.Instr]bool
	subs    []*sg.Value // the values that the calls of listen give (the subscriptions)
}

// noteStreamCall records a call of listen or add of a controller that is made in the function.
func (s *state) noteStreamCall(cc *callCtx) {
	if cc.recv == nil || (cc.sym != streamListen && cc.sym != streamControllerAdd) || s.inDep() {
		return
	}
	ctl := s.controllerOf(cc.recv)
	if ctl == nil {
		return
	}
	v, _ := s.eng.streamCtl.LoadOrStore(ctl, &streamCtl{listens: map[*sg.Instr][]string{}, adds: map[*sg.Instr]bool{}})
	rec := v.(*streamCtl)
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if cc.sym == streamControllerAdd {
		rec.adds[cc.in] = true
		return
	}
	for _, r := range cc.roots {
		if r.V != nil {
			rec.subs = append(rec.subs, throughCopies(r.V))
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

// notePause records a call of pause on a subscription: add does not call the listener of a paused subscription, so the
// controller of the listen that made it is not read to be sync. The pause is not modelled, so this is called for every call.
func (s *state) notePause(cc *callCtx) {
	if cc.recv == nil || cc.sym != subscriptionPause || s.inDep() {
		return
	}
	s.eng.pausedSubs.Store(throughCopies(cc.recv), true)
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
		if sym := r.Instr.Callee.Symbol; sym != streamControllerNew && sym != streamControllerBroadcast {
			continue
		}
		if ctl != nil && ctl != r {
			return nil
		}
		ctl = r
	}
	if ctl == nil || !syncController(ctl.Instr) {
		return nil
	}
	return ctl
}

// syncController says that the call makes a controller whose listeners are called in add: `sync` is the literal true, and
// the callbacks that change the order are not given.
func syncController(in *sg.Instr) bool {
	if len(in.ArgNames) == 0 || len(in.ArgNames) != len(in.Args) {
		return false
	}
	sync := false
	for i, name := range in.ArgNames {
		a := in.Args[i]
		switch name {
		case "sync":
			sync = a != nil && a.Kind == sg.KConst && a.Const != nil && a.Const.Kind == ir.ConstBool && a.Const.Value == "true"
		case "onListen", "onCancel", "onPause", "onResume":
			if a == nil || a.Kind != sg.KConst || (a.Const != nil && a.Const.Kind != ir.ConstNil) {
				return false
			}
		}
	}
	return sync
}

// SyncListenEdges are, after Run, the calls of add of a sync controller with the functions that they call (sorted), and the calls
// of listen whose edges are at those calls of add.
func (e *Engine) SyncListenEdges() (adds map[*sg.Instr][]string, moved map[*sg.Instr]bool) {
	adds = map[*sg.Instr][]string{}
	moved = map[*sg.Instr]bool{}
	e.streamCtl.Range(func(_, v any) bool {
		rec := v.(*streamCtl)
		rec.mu.Lock()
		defer rec.mu.Unlock()
		for _, sub := range rec.subs {
			if _, paused := e.pausedSubs.Load(sub); paused {
				return true
			}
		}
		for add := range rec.adds {
			set := map[string]bool{}
			var from []*sg.Instr
			for l, ids := range rec.listens {
				if !reaches(l, add) {
					continue
				}
				from = append(from, l)
				for _, id := range ids {
					set[id] = true
				}
			}
			if len(set) == 0 || len(set) > maxCallbacks {
				continue
			}
			ids := make([]string, 0, len(set))
			for id := range set {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			adds[add] = ids
			for _, l := range from {
				moved[l] = true
			}
		}
		return true
	})
	return adds, moved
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
