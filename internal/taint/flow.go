package taint

import (
	"regexp"
	"strconv"

	"github.com/yagihash/rivus/internal/fingerprint"
)

// fileURI is the part of a symbol that names a file by its URI, up to the member: it holds the directory of the project.
var fileURI = regexp.MustCompile(`file:[^#]*#`)

// FlowID is the number of the flow from source to sink, which the findings of different categories over the same two places
// share. A place is a position and the symbol there (several symbols can sit at one position). Site IDs and categories are
// left out, and so is the file URI of a symbol, so that the number is the same wherever the project is.
func FlowID(source, sink SiteRef) string {
	var parts []string
	for _, s := range []SiteRef{source, sink} {
		parts = append(parts, s.Position.File, strconv.Itoa(s.Position.Line), strconv.Itoa(s.Position.Column), fileURI.ReplaceAllString(s.Symbol, ""))
	}
	return "fl:" + fingerprint.Hash(parts...)
}
