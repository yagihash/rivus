package modelfile

// Signed is what an entry with a `signature` says: the function it names and the type it is for.
type Signed struct{ Language, Function, Signature string }

// SignatureRow is an entry with a `signature`, and where it is.
type SignatureRow struct {
	Ref
	Signed
}

// signed lists the entry in Layered.Signatures, if it has a signature, and reports whether the options say that the
// program's function has another type (Options.Mismatched): the entry is then left out.
func (l *Layered) signed(x entry[Entry], function, signature string) bool {
	if signature == "" {
		return false
	}
	s := Signed{x.language, function, signature}
	l.Signatures = append(l.Signatures, SignatureRow{x.ref(), s})
	return l.options.Mismatched[s]
}
