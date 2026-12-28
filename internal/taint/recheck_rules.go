package taint

// The rules that recheck (recheck.go) does not follow yet: what they would move does not move, and the answer says so
// when the value does not arrive by another way.

func (f *reFrame) callRows(cc *callCtx, _ reHeap) bool {
	if len(f.w.e.callRowsFor(cc.in, cc.sym)) > 0 {
		f.w.unfollowed["a row of calls of "+cc.sym] = true
	}
	return false
}

func (f *reFrame) implicit(cc *callCtx, _ reHeap) bool {
	if len(cc.in.Callee.Implicit) > 0 {
		f.w.unfollowed["a method that "+cc.sym+" calls on what it is given"] = true
	}
	return false
}

func (f *reFrame) model(cc *callCtx, _ reHeap) bool {
	rules := f.w.e.rules
	if len(rules.Sanitizers[cc.sym])+len(rules.Propagators[cc.sym]) > 0 {
		f.w.unfollowed["the rules of "+cc.sym] = true
	}
	return false
}
