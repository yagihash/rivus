package modelfile

// urlString is the function whose text the engine tells apart by the part of the URL (taint/urlstring.go).
const urlString = "(*net/url.URL).String"

// urlHostFixed is the check that the engine alone puts: no model file can write it (it has no current name), and the
// rules can name it.
const urlHostFixed, urlHostFixedName = "url.host_fixed", "url_host_fixed"

// hidingName is the name that the analysis has for a check that a rule hides on.
func hidingName(check string) (string, bool) {
	if check == urlHostFixed {
		return urlHostFixedName, true
	}
	return currentName(RoleCheck, check)
}

// urlPartsCheck writes on the set the check that the engine puts on the path, the query and the fragment of a URL's text.
func (lw *lowering) urlPartsCheck(part RowPart) {
	san := lw.checkSanitizer(modelCheck{part: part, adds: []string{urlHostFixedName}}, "moves")
	lw.rs.URLPartsCheck = &san
}
