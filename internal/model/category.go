package model

// HasEscapeCaveat reports whether a finding of the category carries the context_dependent_sanitizer note of a path that
// goes through an escaping function for HTML: xss, where the escaping is safe in some places of a page only, and
// css_injection, where it is not known to make a value safe at all.
func HasEscapeCaveat(category string) bool {
	return category == "xss" || category == "css_injection"
}
