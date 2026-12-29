package taint

// heldDests are the places that a write into what the variables at here hold writes (model.Flow.IntoHeld): the objects
// that the pointers stored there point to, and the "/*" of each place, which a summary carries to the caller. Which
// object a variable holds at the call is not told: every one that was ever stored in it is written.
func (s *state) heldDests(here []Loc) []Loc {
	return append(s.elemPointees(here), suffix(here, "*")...)
}
