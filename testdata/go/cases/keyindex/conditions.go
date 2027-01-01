package keyindex

import "example.com/cases/lib"

// Each function here breaks one condition of a search (keyindex.go) and keeps the others: the search is then not one, the
// element it gives may have another key than the argument, and the flow through it stays. Every condition has an element type
// of its own, so that one giving its cells up says nothing of another; xxxBy is the search that names the cells of the type.

type ne struct{ tag, v string }

func neBy(ts []ne, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the comparison that decides is not `==`
func neFind(ts []ne, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag != tag {
			return i
		}
	}
	return -1
}

func NotEqualF() {
	ts := []ne{{tag: "a"}, {tag: "b"}}
	ts[neFind(ts, "b")].v = lib.Source() // @source(notequal)
	lib.Sink(ts[neBy(ts, "a")].v)        // @sink(notequal)
}

type mk struct{ tag, v string }

func mkBy(ts []mk, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the field is compared with a value made from the parameter, not with the parameter
func mkFind(tag string, ts []mk) int {
	want := "x-" + tag
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == want {
			return i
		}
	}
	return -1
}

func MadeKeyF() {
	ts := []mk{{tag: "x-a"}}
	ts[mkFind("a", ts)].v = lib.Source() // @source(madekey)
	lib.Sink(ts[mkBy(ts, "x-a")].v)      // @sink(madekey)
}

type or struct{ tag, v string }

func orBy(ts []or, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the block that returns the index is entered another way than by the equality
func orFind(ts []or, tag string, first bool) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag || first {
			return i
		}
	}
	return -1
}

func OrF() {
	ts := []or{{tag: "a"}}
	ts[orFind(ts, "zz", true)].v = lib.Source() // @source(or)
	lib.Sink(ts[orBy(ts, "a")].v)               // @sink(or)
}

type gs struct{ tag, v string }

func gsBy(ts []gs, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the slice searched is neither a parameter nor a field of one
var gsTable = []gs{{tag: "a"}}

func gsFind(ts []gs, tag string) int {
	for i := 0; i < len(gsTable); i++ {
		if gsTable[i].tag == tag {
			return i
		}
	}
	return -1
}

func GlobalSliceF() {
	ts := []gs{{tag: "b"}}
	ts[gsFind(ts, "a")].v = lib.Source() // @source(globalslice)
	lib.Sink(ts[gsBy(ts, "b")].v)        // @sink(globalslice)
}

type ll struct{ tag, v string }

func llBy(ts []ll, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the index is returned where the equality does not dominate: a key that is not there gives the last element
var llHits int

func llFind(ts []ll, tag string) int {
	i := 0
	for ; i < len(ts)-1; i++ {
		if ts[i].tag == tag {
			llHits++
			break
		}
	}
	return i
}

func LeftLoopF() {
	ts := []ll{{tag: "x"}, {tag: "a"}}
	ts[llFind(ts, "zz")].v = lib.Source() // @source(leftloop)
	lib.Sink(ts[llBy(ts, "a")].v)         // @sink(leftloop)
}

type zm struct{ tag, v string }

func zmBy(ts []zm, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// not found is a constant that is not negative, which is an element
func zmFind(ts []zm, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return 0
}

func ZeroIfMissingF() {
	ts := []zm{{tag: "a"}}
	ts[zmFind(ts, "zz")].v = lib.Source() // @source(zeroifmissing)
	lib.Sink(ts[zmBy(ts, "a")].v)         // @sink(zeroifmissing)
}

type lm struct{ tag, v string }

func lmBy(ts []lm, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// a return that is none of the index, a negative constant and the element made
func lmFind(ts []lm, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return len(ts) - 1
}

func LastIfMissingF() {
	ts := []lm{{tag: "x"}, {tag: "a"}}
	ts[lmFind(ts, "zz")].v = lib.Source() // @source(lastifmissing)
	lib.Sink(ts[lmBy(ts, "a")].v)         // @sink(lastifmissing)
}

type tc struct{ tag, v string }

func tcBy(ts []tc, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the variable compared is not one copy of one element
func tcFind(ts []tc, j int, tag string) int {
	for i := 0; i < len(ts); i++ {
		e := ts[j]
		if i > 0 {
			e = ts[i]
		}
		if e.tag == tag {
			return i
		}
	}
	return -1
}

func TwoCopiesF() {
	ts := []tc{{tag: "x"}, {tag: "a"}}
	ts[tcFind(ts, 1, "a")].v = lib.Source() // @source(twocopies)
	lib.Sink(ts[tcBy(ts, "x")].v)           // @sink(twocopies)
}

type ec struct{ tag, v string }

func ecBy(ts []ec, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the copy compared is written before it is compared
func ecFind(ts []ec, tag string) int {
	for i, e := range ts {
		if e.tag == "" {
			e.tag = "def"
		}
		if e.tag == tag {
			return i
		}
	}
	return -1
}

func EditedCopyF() {
	ts := []ec{{tag: ""}}
	ts[ecFind(ts, "def")].v = lib.Source() // @source(editedcopy)
	lib.Sink(ts[ecBy(ts, "")].v)           // @sink(editedcopy)
}

type mp struct{ tag, v string }

// the elements compared are those of a map, not of a slice
func mpFind(m map[int]mp, tag string) int {
	for i := 0; i < len(m); i++ {
		if m[i].tag == tag {
			return i
		}
	}
	return -1
}

func MapElemsF() {
	m := map[int]mp{}
	m[0] = mp{tag: "a", v: lib.Source()} // @source(mapelems)
	lib.Sink(m[mpFind(m, "a")].v)        // @sink(mapelems)
}

type bl struct{ tag, v string }

type bls struct{ ts, spare []bl }

func (d *bls) by(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the element made is not returned: one less than the last
func (d *bls) make(o *bls, tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	d.ts = append(d.ts, bl{tag: tag})
	return len(d.ts) - 2
}

func BeforeLastF() {
	d := &bls{ts: []bl{{tag: "a"}}}
	o := &bls{ts: []bl{{tag: "a"}}}
	i := d.make(o, "zz")
	d.ts[i].v = lib.Source()    // @source(beforelast)
	lib.Sink(d.ts[d.by("a")].v) // @sink(beforelast)
}

type hf struct{ tag, v string }

type hfs struct{ ts, spare []hf }

func (d *hfs) by(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the index is made from the length by another operator
func (d *hfs) make(o *hfs, tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	d.ts = append(d.ts, hf{tag: tag})
	return len(d.ts) >> 1
}

func HalfF() {
	d := &hfs{ts: []hf{{tag: "x"}, {tag: "a"}}}
	o := &hfs{ts: []hf{{tag: "x"}, {tag: "a"}}}
	i := d.make(o, "zz")
	d.ts[i].v = lib.Source()    // @source(half)
	lib.Sink(d.ts[d.by("a")].v) // @sink(half)
}

type fl struct{ tag, v string }

type fls struct{ ts, spare []fl }

func (d *fls) by(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the length is that of another field
func (d *fls) make(o *fls, tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	d.ts = append(d.ts, fl{tag: tag})
	return len(d.spare) - 1
}

func OtherFieldLenF() {
	d := &fls{ts: []fl{{tag: "a"}}, spare: []fl{{}}}
	o := &fls{ts: []fl{{tag: "a"}}, spare: []fl{{}}}
	i := d.make(o, "zz")
	d.ts[i].v = lib.Source()    // @source(otherfieldlen)
	lib.Sink(d.ts[d.by("a")].v) // @sink(otherfieldlen)
}

type ol struct{ tag, v string }

type ols struct{ ts, spare []ol }

func (d *ols) by(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the length is that of another object
func (d *ols) make(o *ols, tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	d.ts = append(d.ts, ol{tag: tag})
	return len(o.ts) - 1
}

func OtherObjectLenF() {
	d := &ols{ts: []ol{{tag: "a"}}}
	o := &ols{ts: []ol{{tag: "a"}}}
	i := d.make(o, "zz")
	d.ts[i].v = lib.Source()    // @source(otherobjectlen)
	lib.Sink(d.ts[d.by("a")].v) // @sink(otherobjectlen)
}

type fs struct{ tag, v string }

type fss struct{ ts, spare []fs }

func (d *fss) by(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the element with the key is appended to another field
func (d *fss) make(o *fss, tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	d.spare = append(d.spare, fs{tag: tag})
	return len(d.ts) - 1
}

func OtherFieldStoreF() {
	d := &fss{ts: []fs{{tag: "a"}}}
	o := &fss{ts: []fs{{tag: "a"}}}
	i := d.make(o, "zz")
	d.ts[i].v = lib.Source()    // @source(otherfieldstore)
	lib.Sink(d.ts[d.by("a")].v) // @sink(otherfieldstore)
}

type os struct{ tag, v string }

type oss struct{ ts, spare []os }

func (d *oss) by(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the element with the key is appended to another object
func (d *oss) make(o *oss, tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	o.ts = append(o.ts, os{tag: tag})
	return len(d.ts) - 1
}

func OtherObjectStoreF() {
	d := &oss{ts: []os{{tag: "a"}}}
	o := &oss{ts: []os{{tag: "a"}}}
	i := d.make(o, "zz")
	d.ts[i].v = lib.Source()    // @source(otherobjectstore)
	lib.Sink(d.ts[d.by("a")].v) // @sink(otherobjectstore)
}

type om struct{ tag, v string }

type oms struct{ ts, spare []om }

func (d *oms) by(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the element appended has another key than the parameter
func (d *oms) make(o *oms, tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	d.ts = append(d.ts, om{tag: "k"})
	return len(d.ts) - 1
}

func OtherKeyMadeF() {
	d := &oms{ts: []om{{tag: "a"}}}
	o := &oms{ts: []om{{tag: "a"}}}
	i := d.make(o, "zz")
	d.ts[i].v = lib.Source()    // @source(otherkeymade)
	lib.Sink(d.ts[d.by("k")].v) // @sink(otherkeymade)
}

type na struct{ tag, v string }

type nas struct{ ts, spare []na }

func (d *nas) by(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func naKeep(ts []na, e ...na) []na { return ts }

// the call that stores the slice is not append: it adds nothing
func (d *nas) make(o *nas, tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	d.ts = naKeep(d.ts, na{tag: tag})
	return len(d.ts) - 1
}

func NotAppendF() {
	d := &nas{ts: []na{{tag: "a"}}}
	o := &nas{ts: []na{{tag: "a"}}}
	i := d.make(o, "zz")
	d.ts[i].v = lib.Source()    // @source(notappend)
	lib.Sink(d.ts[d.by("a")].v) // @sink(notappend)
}

type tw struct{ tag, v string }

type tws struct{ ts []tw }

func (d *tws) by(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the key field of the element appended is stored twice in the literal's variable: which one it has is not known
func KeySetTwiceF(b bool) {
	d := &tws{}
	e := tw{tag: "a", v: lib.Source()} // @source(keysettwice)
	if b {
		e.tag = "b"
	}
	d.ts = append(d.ts, e)
	lib.Sink(d.ts[d.by("a")].v) // @sink(keysettwice)
}

type of struct{ tag, note, v string }

type ofs struct{ ts []of }

func (d *ofs) by(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the literal stores another field than the key: the key is the zero value
func OtherFieldLiteralF() {
	d := &ofs{}
	d.ts = append(d.ts, of{note: "b", v: lib.Source()}) // @source(otherliteral)
	lib.Sink(d.ts[d.by("")].v)                          // @sink(otherliteral)
}

type sl struct{ tag, v string }

func slBy(ts []sl, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the slice indexed is another parameter than the one searched
func OtherParamSliceF() {
	ts := []sl{{tag: "a"}}
	other := []sl{{tag: "b"}}
	other[slBy(ts, "a")].v = lib.Source() // @source(otherparam)
	lib.Sink(other[slBy(other, "b")].v)   // @sink(otherparam)
}

type of2 struct{ tag, v string }

func of2By(ts []of2, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

type of2s struct{ ts, spare []of2 }

func (d *of2s) by(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the slice indexed is another field than the one searched
func OtherFieldSliceF() {
	d := &of2s{ts: []of2{{tag: "a"}}, spare: []of2{{tag: "b"}}}
	d.spare[d.by("a")].v = lib.Source() // @source(otherfield)
	s := d.spare
	lib.Sink(s[of2By(s, "b")].v) // @sink(otherfield)
}

type br struct{ tag, v string }

type brs struct{ ts []br }

func (d *brs) by(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the one store of the key field of the element appended is on a branch: the key may be the zero value
func KeySetInBranchF(b bool) {
	d := &brs{}
	var e br
	e.v = lib.Source() // @source(keyinbranch)
	if b {
		e.tag = "b"
	}
	d.ts = append(d.ts, e)
	lib.Sink(d.ts[d.by("")].v) // @sink(keyinbranch)
}

type cl struct{ tag, v string }

func clBy(ts []cl, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// an element at a constant index is the one a search finds by its key, whichever key that is
func LiteralReadByKeyF() {
	d := []cl{{tag: "a", v: lib.Source()}} // @source(constliteral)
	lib.Sink(d[clBy(d, "a")].v)            // @sink(constliteral)
}

type cw struct{ tag, v string }

func cwBy(ts []cw, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// an element at a constant index is the one a search finds by its key, whichever key that is
func ConstWriteF() {
	d := []cw{{tag: "a"}}
	d[0].v = lib.Source()       // @source(constwrite)
	lib.Sink(d[cwBy(d, "a")].v) // @sink(constwrite)
}

type cr struct{ tag, v string }

func crBy(ts []cr, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// an element at a constant index is the one a search finds by its key, whichever key that is
func ConstReadF() {
	d := []cr{{tag: "a"}}
	d[crBy(d, "a")].v = lib.Source() // @source(constread)
	lib.Sink(d[0].v)                 // @sink(constread)
}

type cc struct{ tag, v string }

func ccBy(ts []cc, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// an element at a constant index is the one a search finds by its key, whichever key that is
func ConstCopyF() {
	d := []cc{{tag: "a"}}
	d[ccBy(d, "a")].v = lib.Source() // @source(constcopy)
	e := d[0]
	lib.Sink(e.v) // @sink(constcopy)
}

type wh struct{ tag, v string }

func whBy(ts []wh, tag string) int {
	for i := 0; i < len(ts); i++ {
		if ts[i].tag == tag {
			return i
		}
	}
	return -1
}

// the variable appended is written whole after its key field is stored: the key is that of what was copied into it
func WholeAfterKeyF() {
	var d []wh
	o := wh{tag: "a", v: lib.Source()} // @source(wholeafter)
	var e wh
	e.tag = "b"
	e = o
	d = append(d, e)
	lib.Sink(d[whBy(d, "a")].v) // @sink(wholeafter)
}

type aa struct {
	tag, v string
	ok     bool
}

func aaBy(d []aa, tag string) int {
	for i := 0; i < len(d); i++ {
		if d[i].tag == tag {
			return i
		}
	}
	return -1
}

// KeyBeforeBranchF has a later field of the literal that branches: the key is stored in an earlier block, and is still the key.
func KeyBeforeBranchF(x, y bool) {
	var d []aa
	d = append(d, aa{tag: "a", v: lib.Source(), ok: x && y}) // @source(keybeforebranch)
	d = append(d, aa{tag: "b"})
	lib.Sink(d[aaBy(d, "a")].v) // @sink(keybeforebranch)
	lib.Sink(d[aaBy(d, "b")].v) // @sink(none)
}

type ck struct{ tag, v string }

func ckBy(d []ck, tag string) int {
	for i := 0; i < len(d); i++ {
		if d[i].tag == tag {
			return i
		}
	}
	return -1
}

// ConstKeepsKeysApart uses a constant index beside the search, which does not mix the keys.
func ConstKeepsKeysApart() {
	d := []ck{{tag: "a"}, {tag: "b"}}
	d[0].v = "x"
	d[ckBy(d, "a")].v = lib.Source() // @source(constapart)
	lib.Sink(d[ckBy(d, "a")].v)      // @sink(constapart)
	lib.Sink(d[ckBy(d, "b")].v)      // @sink(none)
}
