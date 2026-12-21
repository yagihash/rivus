package graphdb

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// rustStdImplicit gives what the call of a Rust function of std without a body calls in the code of the program. Which functions of std
// do is the rows of runs of the models (rust-std.yaml); the impl they reach, or that they may reach more, is derived from the names in sg
// (sg.RustTypeImplRun and the like). The rows are asked in their order, and the first one that the call is of answers.
func rustStdImplicit(rules *model.Rules, in *sg.Instr) (ids []ir.FuncID, unknown, ok bool) {
	for _, row := range rules.RunsRustRows() {
		switch row.Runs {
		case model.RunsTypeImpl:
			ids, unknown, ok = sg.RustTypeImplRun(in, row.Symbol, row.Trait, row.Method)
		case model.RunsConvertsError:
			// the trait that converts is the row's, the trait of the call is the symbol's, and its method the one the row names
			for _, m := range row.Methods {
				if ids, unknown, ok = sg.RustErrorConversionRun(in, row.Symbol, m, row.Trait, row.Method); ok {
					break
				}
			}
		case model.RunsHeldClosures:
			ids, unknown, ok = sg.RustClosureRun(in, row.Symbol, row.Methods, false)
		case model.RunsGivenClosures:
			ids, unknown, ok = sg.RustClosureRun(in, row.Symbol, row.Methods, true)
		}
		if ok {
			return ids, unknown, true
		}
	}
	return nil, false, false
}
