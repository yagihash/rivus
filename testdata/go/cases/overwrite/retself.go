package overwrite

import "example.com/cases/lib"

// A method that returns its receiver keeps it to itself even when it overwrites nothing of it: the result is the receiver, so a
// store through the result writes over what was stored through the receiver.
type reg struct {
	v     string
	names []string
}

func (r *reg) add(n string) *reg { r.names = append(r.names, n); return r }

func (r *reg) setV(s string) *reg { r.v = s; return r }

func RetSelfOwnC() {
	r := &reg{}
	r.v = lib.Source()
	q := r.add("n")
	q.v = "k"
	lib.SinkAny(r.v)
}

func RetSelfOwnChainC() {
	r := &reg{}
	q := r.setV(lib.Source()).add("n")
	q.setV("k")
	lib.SinkAny(q.v)
}

// the result is not used
func RetSelfOwnDroppedC() {
	r := &reg{}
	r.v = lib.Source()
	r.add("n")
	r.v = "k"
	lib.SinkAny(r.v)
}

// the value comes from the caller
func retSelfOwnAcrossC(s string) {
	r := &reg{v: s}
	r.add("n").v = "k"
	lib.SinkAny(r.v)
}

func setK(r *reg) { r.v = "k" }

// the store is in a callee that is given the result
func retSelfOwnHelperC(s string) {
	r := &reg{v: s}
	setK(r.add("n"))
	lib.SinkAny(r.v)
}

func RetSelfOwnAcross() {
	retSelfOwnAcrossC(lib.Source())
	retSelfOwnHelperC(lib.Source())
}

func (r *reg) addOrNew(n string, c bool) *reg {
	r.names = append(r.names, n)
	if c {
		return &reg{}
	}
	return r
}

// the result may be another object
func RetSelfOwnOrOtherF(c bool) {
	r := &reg{v: lib.Source()}
	r.addOrNew("n", c).v = "k"
	lib.SinkAny(r.v)
}

func (r *reg) addOrNil(c bool) *reg {
	if c {
		return nil
	}
	return r
}

// the result may be nil
func RetSelfOwnOrNilF(c bool) {
	r := &reg{v: lib.Source()}
	if q := r.addOrNil(c); q != nil {
		q.v = "k"
	}
	lib.SinkAny(r.v)
}

// the store is on one branch
func RetSelfOwnBranchF(c bool) {
	r := &reg{v: lib.Source()}
	q := r.add("n")
	if c {
		q.v = "k"
	}
	lib.SinkAny(r.v)
}

// prev is the object of the first iteration, and the store through it is not one of the object read
func RetSelfOwnLoopF(n int) {
	var prev *reg
	for i := 0; i < n; i++ {
		r := &reg{v: lib.Source()}
		if i == 0 {
			prev = r.add("n")
		}
		prev.v = "k"
		lib.SinkAny(r.v)
	}
}

// the value is stored through the receiver after the result is taken, and read through the result
func retSelfOwnThroughF(s string) {
	r := &reg{}
	q := r.add("n")
	r.v = s
	lib.SinkAny(q.v)
}

func RetSelfOwnThroughAcross() { retSelfOwnThroughF(lib.Source()) }

func (r *reg) show() *reg { lib.SinkAny(r.v); return r }

// the method reads before the store
func RetSelfOwnReadF() {
	r := &reg{v: lib.Source()}
	r.show().v = "k"
}

func fillReg(r *reg) { r.v = lib.Source() }

// a goroutine is given the result and may write after the store
func RetSelfOwnGoF() {
	r := &reg{}
	go fillReg(r.add("n"))
	r.v = "k"
	lib.SinkAny(r.v)
}

func (r *reg) spawn() *reg { go fillReg(r); return r }

// the method starts the goroutine that writes
func RetSelfOwnSpawnF() {
	r := &reg{}
	q := r.spawn()
	q.v = "k"
	lib.SinkAny(r.v)
}
