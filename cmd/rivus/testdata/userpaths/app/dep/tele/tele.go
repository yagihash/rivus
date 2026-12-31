package tele

// Tag, Kept and Rec stand for a library whose bodies rows replace.
func Tag(s string) string { return s }

func Kept(s string) string { return s }

type Rec struct{ s string }

func (r *Rec) Put(s string) { r.s = s }
