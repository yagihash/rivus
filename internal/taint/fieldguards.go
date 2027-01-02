package taint

import (
	"slices"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The guard of a call through an interface (dispatchGuards) whose receiver, or of a call of a function value
// (valueGuards) whose function, is read from a field of a parameter: a flow through one candidate is real only if the
// object given as that parameter holds its type, or the function, in the field. A call that passes an object it made
// asks objectWalk (fieldvalues.go) what the field of that object may hold.

// receiverParam is the parameter that says what type the receiver recv of a call in fn has: recv itself (field is
// empty), or the parameter whose field it is read from.
func receiverParam(fn *sg.Func, recv *sg.Value) (param *sg.Value, field string, ok bool) {
	if recv.Kind == sg.KParam {
		return recv, "", true
	}
	if recv.Kind != sg.KResult || recv.Instr == nil || recv.Instr.Op != ir.OpFieldLoad || !decidesByFields(fn) {
		return nil, "", false
	}
	obj := recv.Instr.Args[0]
	if obj.Kind != sg.KParam {
		return nil, "", false
	}
	return obj, recv.Instr.IR.Field, true
}

// heldName is what the guard of a receiver speaks of, as written in its condition.
func heldName(param, field string) string {
	if field == "" {
		return param
	}
	return param + "." + field
}

// fieldAnswers are the answers of objectWalk, which is asked about the same object for every element of a summary.
type fieldAnswers struct {
	walk *objectWalk
	memo sync.Map // fieldQuestion -> fieldAnswer
}

type fieldQuestion struct {
	obj   *sg.Value
	field string
}

type fieldAnswer struct {
	values fieldValues
	why    untraced
}

func (f *fieldAnswers) of(obj *sg.Value, field string) (fieldValues, untraced) {
	q := fieldQuestion{obj, field}
	if a, ok := f.memo.Load(q); ok {
		return a.(fieldAnswer).values, a.(fieldAnswer).why
	}
	values, why := f.walk.of(obj, field)
	f.memo.Store(q, fieldAnswer{values, why})
	return values, why
}

func (e *Engine) fieldAnswers() *fieldAnswers {
	e.objectsOnce.Do(func() { e.objects = &fieldAnswers{walk: newObjectWalk(e.prog, e.builtTypes())} })
	return e.objects
}

// heldExcludes says whether the object obj, passed for the parameter of the guard's function, cannot take the way of
// d: every store to the field is seen, and each is of a type (or, for a call of a function value, is a function) that
// cannot. A field that nothing is stored in holds its zero value, whose type is not told, so it excludes nothing. A
// function that the call does not list says that the candidates are not all that the field holds: nothing is excluded.
func (ci *callInfo) heldExcludes(d *dispatchSpec, obj *sg.Value) bool {
	values, why := ci.fields.of(obj, d.field)
	if why != "" {
		return false
	}
	if d.fnID != "" {
		return len(values.types) == 0 && len(values.funcs) > 0 && !slices.Contains(values.funcs, d.fnID) &&
			!slices.ContainsFunc(values.funcs, func(f string) bool { return !slices.Contains(d.all, f) })
	}
	if len(values.types) == 0 {
		return false
	}
	for _, t := range values.types {
		if !d.excludes(t) {
			return false
		}
	}
	return true
}
