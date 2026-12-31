package main

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/taint"
)

// ruleNames gives the names of the user's rule files where what a row says of its file is written out. The sources and
// sinks of a layering know a file by its number (layerer.compose) in the place of a sink, the items of already_checked
// and the place of empty_when_received, and so do the signed entries: whatever writes one of those out asks here. The
// zero value is for rules that no file of the user's was layered into.
type ruleNames struct{ back *strings.Replacer }

// relaidRowNames are the names of the rows of the files that were layered again (ruleBundles.keepForLater): the number
// that the second layering knows a file by, not its path.
var relaidRowNames = ruleNames{strings.NewReplacer("#file", "#user")}

// of puts the name of the file into s, which is a file's name or a place in one.
func (n ruleNames) of(s string) string {
	if n.back == nil {
		return s
	}
	return n.back.Replace(s)
}

// checks names the files of the items of already_checked of flows, and orders the items of each flow by those names
// (model.CompareGuarantees): the order of the numbers is not that of the names among the files that rivus ships.
func (n ruleNames) checks(flows []*taint.CheckedFlow) {
	item := func(c taint.SourceCheck) model.Guarantee {
		return model.Guarantee{Check: c.Label, GuaranteedBy: c.GuaranteedBy, File: c.File, Line: c.Line}
	}
	for _, f := range flows {
		for i := range f.Checks {
			f.Checks[i].File = n.of(f.Checks[i].File)
		}
		slices.SortFunc(f.Checks, func(a, b taint.SourceCheck) int { return model.CompareGuarantees(item(a), item(b)) })
	}
}
