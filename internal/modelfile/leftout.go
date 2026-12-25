package modelfile

import (
	"fmt"
	"strings"
)

// leftOut keeps, for each target, what a flag left out of it. Set.Load saw those items, so a clash between the ones
// that stay can be for want of one of them, and the fix that the error names can be there already, in an item left out.
type leftOut map[ChangeTarget][]string

// add keeps an item of the target, if it is a flag that leaves it out. kind is what the item is: row, cancel or extend.
func (o leftOut) add(t ChangeTarget, kind, out string, at Ref) {
	if out != ExcludedByFlag {
		return
	}
	file := at.File.Name
	if at.File.Bundled {
		file = "bundled " + file
	}
	o[t] = append(o[t], fmt.Sprintf("the %s at %s:%d", kind, file, at.Line))
}

// note is what the errors about the target end their message with.
func (o leftOut) note(t ChangeTarget) string {
	if len(o[t]) == 0 {
		return ""
	}
	return " (a flag leaves out " + strings.Join(o[t], ", ") + ")"
}
