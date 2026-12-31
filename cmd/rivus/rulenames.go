package main

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/taint"
)

// ruleNames gives the names of the user's rule files where what a row says of its file is written out. The sources and
// sinks of a layering know a file by its number (layerer.compose) in the place of a sink, the items of already_checked
// and the place of empty_when_received, and so do the signed entries: whatever writes one of those out asks here. What a
// set says of its own file is written with model.Rules.Written.
type ruleNames struct{ model.FileNames }

// relaidRowNames are the names of the rows of the files that were layered again (ruleBundles.keepForLater): the number
// that the second layering knows a file by, not its path.
var relaidRowNames = ruleNames{model.NewFileNames(strings.NewReplacer("#file", "#user"))}

// checks names the files of the items of already_checked of flows, and orders the items of each flow by those names
// (model.CompareGuarantees): the order of the numbers is not that of the names among the files that rivus ships.
func (n ruleNames) checks(flows []*taint.CheckedFlow) {
	item := func(c taint.SourceCheck) model.Guarantee {
		return model.Guarantee{Check: c.Label, GuaranteedBy: c.GuaranteedBy, File: c.File, Line: c.Line}
	}
	for _, f := range flows {
		for i := range f.Checks {
			f.Checks[i].File = n.Of(f.Checks[i].File)
		}
		slices.SortFunc(f.Checks, func(a, b taint.SourceCheck) int { return model.CompareGuarantees(item(a), item(b)) })
	}
}
