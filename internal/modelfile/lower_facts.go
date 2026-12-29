package modelfile

import (
	"github.com/yagihash/rivus/internal/libfacts"
	"github.com/yagihash/rivus/internal/model"
)

// fileFacts turns the `facts` of the file. Those that run code, play a part, read a setting or say what a package
// variable holds are rows of the rule set. The analysis reads the others, about types, functions and packages of Go,
// from internal/libfacts and not from a rule set: such a fact makes nothing here, and one that the table does not have
// is an error.
func (lw *lowering) fileFacts() {
	// inTable refuses a fact of the file that the analysis would not know.
	inTable := func(line int, key string, has bool) {
		if lw.m.Language != "go" || !has {
			lw.no(Ref{lw.m.id(), line}, "facts."+key, "is not in the table of library facts of the analysis")
		}
	}
	for _, f := range lw.m.Facts {
		switch f := f.(type) {
		case *RunsFact:
			lw.rs.Runs = append(lw.rs.Runs, f.RunsRow)
		case *RoleFact:
			lw.rs.Roles = append(lw.rs.Roles, f.RoleRow)
		case *ConfigReadFact:
			if lw.l.options.Mismatched[Signed{lw.m.Language, f.Function, f.Signature}] {
				continue
			}
			lw.rs.ConfigReads = append(lw.rs.ConfigReads, model.ConfigRead{Symbol: f.Function})
		case *GlobalFact:
			lw.rs.Globals = append(lw.rs.Globals, model.GlobalRule{Symbol: f.Global, Holds: f.Holds})
		case *TypeFact:
			if f.KeepsWrites {
				inTable(f.Line, "keeps_writes", libfacts.KeepsWrites[f.Type])
			} else {
				inTable(f.Line, "holds_writes_as_content", libfacts.ContentWriters[f.Type])
			}
		case *FunctionFact:
			has, ok := libfacts.Functions[f.Function]
			inTable(f.Line, "operand_methods_to", ok && has == libfacts.OperandMethods{To: f.OperandMethodsTo.Text, Only: f.OnlyOperandMethods})
		case *PackageFact:
			inTable(f.Line, "recovers_panics", libfacts.RecoveringPackages[f.Package])
		}
	}
}
