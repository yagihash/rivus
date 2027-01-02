package main

import "github.com/yagihash/rivus/internal/ir"

// notMerged are the fields of ir.Program that mergeProgram leaves out, each with why. A field of ir.Program is merged
// there or listed here: one that is neither would be lost without a word when several languages are read.
var notMerged = map[string]string{
	"Funcs":          "loadLangs keeps them in memory or leaves them on disk",
	"ValuesResolved": "set on the merged program by internal/valuecalls",
	"Narrowing":      "set on the merged program by internal/valuecalls",
	"canonType":      "a cache of CanonType",
}

// mergeProgram adds what the program of one language says to merged. alone says that it is the only language.
func mergeProgram(merged, p *ir.Program, alone bool) {
	merged.Impls = append(merged.Impls, p.Impls...)
	merged.Types = append(merged.Types, p.Types...)
	merged.LibraryTypes = append(merged.LibraryTypes, p.LibraryTypes...)
	merged.DefinedTypes = append(merged.DefinedTypes, p.DefinedTypes...)
	merged.LibraryDefinedTypes = append(merged.LibraryDefinedTypes, p.LibraryDefinedTypes...)
	// the other names an extractor gives an item besides where it is defined: the rules are read through them (model.Rules.Fit)
	merged.TypeAliases = append(merged.TypeAliases, p.TypeAliases...)
	merged.Instances = append(merged.Instances, p.Instances...)
	merged.NamedTypes = append(merged.NamedTypes, p.NamedTypes...)
	merged.WholeModules = append(merged.WholeModules, p.WholeModules...)
	merged.BoxedWrites = append(merged.BoxedWrites, p.BoxedWrites...)
	merged.Globals = append(merged.Globals, p.Globals...)
	merged.Texts = append(merged.Texts, p.Texts...)
	merged.CallTexts = append(merged.CallTexts, p.CallTexts...)
	merged.FuncTexts = append(merged.FuncTexts, p.FuncTexts...)
	merged.LoadErrors = append(merged.LoadErrors, p.LoadErrors...)
	merged.TestsSkipped = merged.TestsSkipped.Add(p.TestsSkipped)
	merged.BodiesNotRead = append(merged.BodiesNotRead, p.BodiesNotRead...)
	merged.DepsNotRead = append(merged.DepsNotRead, p.DepsNotRead...)
	merged.FnSkipped = append(merged.FnSkipped, p.FnSkipped...)
	merged.FuncTypes = append(merged.FuncTypes, p.FuncTypes...)
	merged.ClosedWorldCalls += p.ClosedWorldCalls
	merged.ClosedWorldDoubted += p.ClosedWorldDoubted
	// (a program of several languages is not read as a closed world: what the other language calls is not said)
	merged.CallerMarks = alone && p.CallerMarks
	merged.Files = append(merged.Files, p.Files...)
}
