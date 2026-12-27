// Package libfacts is the one table of what rivus knows of a library that is not a row of the model (a flow, a source,
// a sink or a check): facts about a type, a function or a package. The `facts` section of a model file
// (internal/modelfile) writes the same facts, one a line; a test there holds the two together. Names of types and
// functions of the Rust standard library are not here: they are part of how the analysis works.
package libfacts

import "strings"

// KeepsWrites are the concrete types of io.Writer whose writes go nowhere else (go/types strings).
var KeepsWrites = map[string]bool{"*os.File": true, "*bytes.Buffer": true, "*strings.Builder": true}

// ContentWriters are the types of a library whose writes are their content only, which the rows of the model read back
// (go/types strings without the `*` of a pointer). A flow into the content of such a writer does not write the writer as
// a whole.
var ContentWriters = map[string]bool{"bytes.Buffer": true, "strings.Builder": true}

// HoldsWritesAsContent says whether a value of typ (go/types string), or what it points to, is of a type in ContentWriters.
func HoldsWritesAsContent(typ string) bool { return ContentWriters[strings.TrimLeft(typ, "*")] }

// OperandMethods is a fact about a function that calls methods of its operands (fmt calls String and Error).
type OperandMethods struct {
	// To is where what the methods return goes, a destination of the model (`result`, `arg0.content`).
	To string
	// Only says that the result of the function is what the method returns and nothing of the operand itself.
	Only bool
}

// Functions are the functions (go/types FullName) whose result holds what the methods of their operands return.
var Functions = map[string]OperandMethods{
	"fmt.Sprint":    {To: "result"},
	"fmt.Sprintln":  {To: "result"},
	"fmt.Sprintf":   {To: "result"},
	"fmt.Errorf":    {To: "result"},
	"fmt.Append":    {To: "result"},
	"fmt.Appendln":  {To: "result"},
	"fmt.Appendf":   {To: "result"},
	"fmt.Fprint":    {To: "arg0.content"},
	"fmt.Fprintln":  {To: "arg0.content"},
	"fmt.Fprintf":   {To: "arg0.content"},
	"errors.Unwrap": {To: "result", Only: true},
}

// RecoveringPackages are the packages whose functions recover the panic of a method that they call on what they are
// given.
var RecoveringPackages = map[string]bool{"fmt": true}

// RecoversPanics says whether the function at symbol (go/types FullName) is of a package in RecoveringPackages.
func RecoversPanics(symbol string) bool {
	for pkg := range RecoveringPackages {
		if strings.HasPrefix(symbol, pkg+".") {
			return true
		}
	}
	return false
}
