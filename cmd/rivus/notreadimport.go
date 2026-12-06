package main

import "strings"

// notReadImport is the import that a dependency_not_read message names ("import '../x.dart' (line 2)"), for the line
// on stderr. The whole message when it does not have the shape (the line then says more, not less).
func notReadImport(msg string) string {
	rest, ok := strings.CutPrefix(msg, "dependency_not_read: the ")
	if !ok {
		return msg
	}
	if i := strings.Index(rest, " is a relative path"); i > 0 {
		return rest[:i]
	}
	return msg
}
