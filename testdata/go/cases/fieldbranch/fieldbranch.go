// Package fieldbranch holds branches on a field that only holds constants of the program: the side that no store can take
// reaches no sink. Each condition under which a field may be written where no store is seen is a pair with a finding that stays.
// The types are unexported where a case is quiet: the fields of an exported one may be set by the code that uses the package.
package fieldbranch

import (
	"encoding/json"

	"example.com/cases/lib"
)

// false written at the call: quiet.
type off struct {
	on bool
	n  string
}

func offRun(o off, s string) {
	if o.on {
		lib.Sink(s)
	}
}
func Off() {
	v := lib.Source()
	offRun(off{on: false}, v)
}

// a field left out holds the zero value: quiet.
type omitted struct {
	on bool
	n  string
}

func omittedRun(o omitted, s string) {
	if o.on {
		lib.Sink(s)
	}
}
func Omitted() {
	v := lib.Source()
	omittedRun(omitted{n: "x"}, v)
}

// through a pointer: quiet.
type ptr struct{ on bool }

func ptrRun(o *ptr, s string) {
	if o.on {
		lib.Sink(s)
	}
}
func Ptr() {
	ptrRun(&ptr{}, lib.Source())
}

// true written somewhere: found.
type on struct {
	on bool
	n  string
}

func onRun(o on, s string) {
	if o.on {
		lib.Sink(s) // @sink(on)
	}
}
func On() {
	v := lib.Source() // @source(on)
	onRun(on{on: true}, v)
}

// a comparison with a constant no store writes: quiet.
type mode struct {
	mode string
	n    string
}

func modeRun(o mode, s string) {
	if o.mode == "b" {
		lib.Sink(s)
	}
}
func Mode() {
	v := lib.Source()
	modeRun(mode{mode: "a"}, v)
}

// a comparison with a constant a store writes: found.
type modeSet struct {
	mode string
	n    string
}

func modeSetRun(o modeSet, s string) {
	if o.mode == "b" {
		lib.Sink(s) // @sink(modeSet)
	}
}
func Modeset() {
	v := lib.Source() // @source(modeSet)
	modeSetRun(modeSet{mode: "b"}, v)
}

// the zero value equals the constant compared: found.
type zeroed struct {
	mode string
	n    string
}

func zeroedRun(o zeroed, s string) {
	if o.mode == "" {
		lib.Sink(s) // @sink(zeroed)
	}
}
func Zeroed() {
	v := lib.Source() // @source(zeroed)
	zeroedRun(zeroed{}, v)
}

// a named type keeps the zero of the kind stored: quiet.
type level int

type leveled struct{ lv level }

func leveledRun(o leveled, s string) {
	if o.lv == 2 {
		lib.Sink(s)
	}
}
func Leveled() {
	leveledRun(leveled{lv: 1}, lib.Source())
}

// a field of a field, stored as a whole: quiet.
type opts struct{ verbose bool }

type index struct{ opt opts }

func (x *index) open(o opts) { x.opt = o }

func (x *index) add(s string) {
	if x.opt.verbose {
		lib.Sink(s)
	}
}
func Index() {
	x := &index{}
	x.open(opts{verbose: false})
	x.add(lib.Source())
}

// a value that is not a constant: found.
type computed struct {
	on bool
	n  string
}

func computedRun(o computed, s string) {
	if o.on {
		lib.Sink(s) // @sink(computed)
	}
}
func Computed() {
	v := lib.Source() // @source(computed)
	computedRun(computed{on: len(v) > 0}, v)
}

// a constant through a parameter of a plain function: quiet.
type built struct{ on bool }

func newBuilt(on bool) built { return built{on: on} }

func builtRun(o built, s string) {
	if o.on {
		lib.Sink(s)
	}
}
func Built() {
	builtRun(newBuilt(false), lib.Source())
}

// another call of the same constructor passes true: found.
type built2 struct{ on bool }

func newBuilt2(on bool) built2 { return built2{on: on} }

func built2Run(o built2, s string) {
	if o.on {
		lib.Sink(s) // @sink(built2)
	}
}
func Built2() {
	_ = newBuilt2(true)
	built2Run(newBuilt2(false), lib.Source()) // @source(built2)
}

// a store through the address of the field: found.
type addressed struct {
	on bool
	n  string
}

func addressedRun(o addressed, s string) {
	if o.on {
		lib.Sink(s) // @sink(addressed)
	}
}
func Addressed() {
	o := addressed{}
	set(&o.on)
	v := lib.Source() // @source(addressed)
	addressedRun(o, v)
}

// a store of the field of a variable of the package: found.
type global struct{ on bool }

var shared global

func globalRun(o global, s string) {
	if o.on {
		lib.Sink(s) // @sink(global)
	}
}
func Global() {
	shared.on = true
	globalRun(shared, lib.Source()) // @source(global)
}

// a store through another name of the object: found.
type aliased struct {
	on bool
	n  string
}

func aliasedRun(o aliased, s string) {
	if o.on {
		lib.Sink(s) // @sink(aliased)
	}
}
func Aliased() {
	o := &aliased{}
	p := o
	p.on = true
	v := lib.Source() // @source(aliased)
	aliasedRun(*o, v)
}

// read from JSON by reflection: found.
type decoded struct {
	on bool
	n  string
}

func decodedRun(o decoded, s string) {
	if o.on {
		lib.Sink(s) // @sink(decoded)
	}
}
func Decoded() {
	var o decoded
	_ = json.Unmarshal(nil, &o)
	v := lib.Source() // @source(decoded)
	decodedRun(o, v)
}

// held by an object that is converted to an interface: found.
type inner struct{ on bool }

type outer struct{ in []inner }

func innerRun(o inner, s string) {
	if o.on {
		lib.Sink(s) // @sink(inner)
	}
}
func Outer() {
	o := &outer{in: []inner{{}}}
	lib.SinkAny(o)
	innerRun(o.in[0], lib.Source()) // @source(inner)
}

// converted to another struct type, which is written: found.
type from struct{ on bool }

type to struct{ on bool }

func fromRun(o from, s string) {
	if o.on {
		lib.Sink(s) // @sink(from)
	}
}
func From() {
	t := to{}
	t.on = true
	fromRun(from(t), lib.Source()) // @source(from)
}

// given to a function whose body is not read: found.
type filled struct {
	on bool
	n  string
}

func filledRun(o filled, s string) {
	if o.on {
		lib.Sink(s) // @sink(filled)
	}
}
func Filled() {
	var o filled
	fill(&o)
	v := lib.Source() // @source(filled)
	filledRun(o, v)
}

// an exported field of an exported type: the code that uses the package may set it: found.
type Public struct{ On bool }

func publicRun(o Public, s string) {
	if o.On {
		lib.Sink(s) // @sink(public)
	}
}
func UsePublic() {
	publicRun(Public{}, lib.Source()) // @source(public)
}

// a constant that reaches the field through a parameter of a method, which code that no call shows may call too (through an
// interface): found.
type held struct{ on bool }

func (h *held) turn(on bool) { h.on = on }

func heldRun(o *held, s string) {
	if o.on {
		lib.Sink(s) // @sink(held)
	}
}

func Held() {
	h := &held{}
	h.turn(false)
	heldRun(h, lib.Source()) // @source(held)
}

// an exported field of an unexported type that an exported function hands out: the code that uses the package may set it:
// found.
type handed struct{ On bool }

func NewHanded() *handed { return &handed{} }

func handedRun(o *handed, s string) {
	if o.On {
		lib.Sink(s) // @sink(handed)
	}
}

func UseHanded() {
	handedRun(NewHanded(), lib.Source()) // @source(handed)
}

// a store through an alias of the type: found.
type aliasedStore struct{ on bool }
type sameStore = aliasedStore

func turnOn(o *sameStore) { o.on = true }

func aliasedStoreRun(o *aliasedStore, s string) {
	if o.on {
		lib.Sink(s) // @sink(aliasStore)
	}
}

func AliasStore() {
	o := &aliasedStore{}
	turnOn(o)
	aliasedStoreRun(o, lib.Source()) // @source(aliasStore)
}

// the address of a field taken through an alias of the pointer type: found.
type aliasedAddr struct{ on bool }
type samePointer = *aliasedAddr

func turnOnThrough(o samePointer) { set(&o.on) }

func aliasedAddrRun(o *aliasedAddr, s string) {
	if o.on {
		lib.Sink(s) // @sink(aliasAddr)
	}
}

func AliasAddr() {
	o := &aliasedAddr{}
	turnOnThrough(o)
	aliasedAddrRun(o, lib.Source()) // @source(aliasAddr)
}

// an alias declared in a function, which the IR does not list: found.
type localAliased struct{ on bool }

func localAliasedRun(o *localAliased, s string) {
	if o.on {
		lib.Sink(s) // @sink(localAlias)
	}
}

func LocalAlias() {
	type same = localAliased
	localAliasedRun(&same{on: true}, lib.Source()) // @source(localAlias)
}

// a generic alias, which the IR does not list: found.
type genericAliased struct{ on bool }
type ptrTo[T any] = *T

func turnOnGeneric(o ptrTo[genericAliased]) { o.on = true }

func genericAliasedRun(o *genericAliased, s string) {
	if o.on {
		lib.Sink(s) // @sink(genericAlias)
	}
}

func GenericAlias() {
	o := &genericAliased{}
	turnOnGeneric(o)
	genericAliasedRun(o, lib.Source()) // @source(genericAlias)
}

// an alias in a function under the name of another struct of the package: found.
type namesake struct{ on bool }
type meant struct{ on bool }

func meantRun(o *meant, s string) {
	if o.on {
		lib.Sink(s) // @sink(namesake)
	}
}

func Namesake() {
	type namesake = meant
	o := &namesake{}
	o.on = true
	meantRun(o, lib.Source()) // @source(namesake)
}

func set(p *bool) { *p = true }

// fill has no body here (fill.s).
func fill(o *filled)
