package taint

import (
	"regexp"
	"strconv"

	"github.com/yagihash/rivus/internal/fingerprint"
)

// fileURI is the part of a symbol that names a file by its URI, up to the member: it holds the directory of the project.
var fileURI = regexp.MustCompile(`file:[^#]*#`)

// placeParts are what tells one place from another: a position and the symbol there (several symbols can sit at one
// position). Site IDs are left out, and so is the file URI of a symbol, so that they are the same wherever the project is.
func placeParts(s SiteRef) []string {
	return []string{s.Position.File, strconv.Itoa(s.Position.Line), strconv.Itoa(s.Position.Column), fileURI.ReplaceAllString(s.Symbol, "")}
}

// PlaceID is the number of one place (placeParts): the sink of findings that are compared between two results.
func PlaceID(s SiteRef) string { return "pl:" + fingerprint.Hash(placeParts(s)...) }

// FlowID is the number of the flow from source to sink, which the findings of different categories over the same two places
// share. Categories are left out.
func FlowID(source, sink SiteRef) string {
	return "fl:" + fingerprint.Hash(append(placeParts(source), placeParts(sink)...)...)
}
