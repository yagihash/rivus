// Package absorbwhole: a function returns the whole of a parameter and a part of it wrapped in a struct of one field. Box is a
// source as a whole, and its field Host has a rule of its own that gives it no label: Host is found where the source has
// forgotten its type, which what a call that is not read made of a value has (Elem.whole). Every function calls itself, so that
// it is solved twice and its summaries are joined; the ones that end in Inline do the same in one function.
// TestAbsorbKeepsTheCollectedPart reads this file as the module zz.
package absorbwhole

type Wrap struct{ S string }

type Box struct {
	W    Wrap
	Host string
	Path string
}

func Get() *Box { return nil }

func Out(s any) {}

var opaque func(any) any

var again bool

// The whole without the mark: what a callee gave back.
func inner(b *Box) any { return opaque(b) }

func wholeCollectedPartCollectedWholeFirst(b *Box) any {
	if again {
		return wholeCollectedPartCollectedWholeFirst(b)
	}
	if again {
		return opaque(b)
	}
	return opaque(b.W)
}

func wholeCollectedPartCollectedWholeFirstHost() {
	Out(wholeCollectedPartCollectedWholeFirst(Get()).(*Box).Host)
}

func wholeCollectedPartCollectedWholeFirstPath() {
	Out(wholeCollectedPartCollectedWholeFirst(Get()).(*Box).Path)
}

func wholeCollectedPartCollectedInlineHost() {
	b := Get()
	var r any = opaque(b)
	if again {
		r = opaque(b.W)
	}
	Out(r.(*Box).Host)
}

func wholeCollectedPartCollectedInlinePath() {
	b := Get()
	var r any = opaque(b)
	if again {
		r = opaque(b.W)
	}
	Out(r.(*Box).Path)
}

func wholeCollectedPartCollectedPartFirst(b *Box) any {
	if again {
		return wholeCollectedPartCollectedPartFirst(b)
	}
	if again {
		return opaque(b.W)
	}
	return opaque(b)
}

func wholeCollectedPartCollectedPartFirstHost() {
	Out(wholeCollectedPartCollectedPartFirst(Get()).(*Box).Host)
}

func wholeCollectedPartCollectedPartFirstPath() {
	Out(wholeCollectedPartCollectedPartFirst(Get()).(*Box).Path)
}

func wholeCollectedPartPlainWholeFirst(b *Box) any {
	if again {
		return wholeCollectedPartPlainWholeFirst(b)
	}
	if again {
		return opaque(b)
	}
	return b.W
}

func wholeCollectedPartPlainWholeFirstHost() {
	Out(wholeCollectedPartPlainWholeFirst(Get()).(*Box).Host)
}

func wholeCollectedPartPlainWholeFirstPath() {
	Out(wholeCollectedPartPlainWholeFirst(Get()).(*Box).Path)
}

func wholeCollectedPartPlainInlineHost() {
	b := Get()
	var r any = opaque(b)
	if again {
		r = b.W
	}
	Out(r.(*Box).Host)
}

func wholeCollectedPartPlainInlinePath() {
	b := Get()
	var r any = opaque(b)
	if again {
		r = b.W
	}
	Out(r.(*Box).Path)
}

func wholeCollectedPartPlainPartFirst(b *Box) any {
	if again {
		return wholeCollectedPartPlainPartFirst(b)
	}
	if again {
		return b.W
	}
	return opaque(b)
}

func wholeCollectedPartPlainPartFirstHost() { Out(wholeCollectedPartPlainPartFirst(Get()).(*Box).Host) }

func wholeCollectedPartPlainPartFirstPath() { Out(wholeCollectedPartPlainPartFirst(Get()).(*Box).Path) }

func wholeCalleePartCollectedWholeFirst(b *Box) any {
	if again {
		return wholeCalleePartCollectedWholeFirst(b)
	}
	if again {
		return inner(b)
	}
	return opaque(b.W)
}

func wholeCalleePartCollectedWholeFirstHost() {
	Out(wholeCalleePartCollectedWholeFirst(Get()).(*Box).Host)
}

func wholeCalleePartCollectedWholeFirstPath() {
	Out(wholeCalleePartCollectedWholeFirst(Get()).(*Box).Path)
}

func wholeCalleePartCollectedInlineHost() {
	b := Get()
	var r any = inner(b)
	if again {
		r = opaque(b.W)
	}
	Out(r.(*Box).Host)
}

func wholeCalleePartCollectedInlinePath() {
	b := Get()
	var r any = inner(b)
	if again {
		r = opaque(b.W)
	}
	Out(r.(*Box).Path)
}

func wholeCalleePartCollectedPartFirst(b *Box) any {
	if again {
		return wholeCalleePartCollectedPartFirst(b)
	}
	if again {
		return opaque(b.W)
	}
	return inner(b)
}

func wholeCalleePartCollectedPartFirstHost() {
	Out(wholeCalleePartCollectedPartFirst(Get()).(*Box).Host)
}

func wholeCalleePartCollectedPartFirstPath() {
	Out(wholeCalleePartCollectedPartFirst(Get()).(*Box).Path)
}

func wholeCalleePartPlainWholeFirst(b *Box) any {
	if again {
		return wholeCalleePartPlainWholeFirst(b)
	}
	if again {
		return inner(b)
	}
	return b.W
}

func wholeCalleePartPlainWholeFirstHost() { Out(wholeCalleePartPlainWholeFirst(Get()).(*Box).Host) }

func wholeCalleePartPlainWholeFirstPath() { Out(wholeCalleePartPlainWholeFirst(Get()).(*Box).Path) }

func wholeCalleePartPlainInlineHost() {
	b := Get()
	var r any = inner(b)
	if again {
		r = b.W
	}
	Out(r.(*Box).Host)
}

func wholeCalleePartPlainInlinePath() {
	b := Get()
	var r any = inner(b)
	if again {
		r = b.W
	}
	Out(r.(*Box).Path)
}

func wholeCalleePartPlainPartFirst(b *Box) any {
	if again {
		return wholeCalleePartPlainPartFirst(b)
	}
	if again {
		return b.W
	}
	return inner(b)
}

func wholeCalleePartPlainPartFirstHost() { Out(wholeCalleePartPlainPartFirst(Get()).(*Box).Host) }

func wholeCalleePartPlainPartFirstPath() { Out(wholeCalleePartPlainPartFirst(Get()).(*Box).Path) }
