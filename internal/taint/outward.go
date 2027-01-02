package taint

import (
	"go/token"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// outward says what code that is not in the analysis can use of the program: which functions it can call and which fields
// it can write. It is told unit by unit (a Go package, a Dart library), by what the language lets another module or
// package import; a main in one unit says nothing of another. Whatever is not known to be out of reach is within it.
//
//   - Go: nothing can import a main package. Only the module can import a package under internal/, so its functions are
//     all called by what is read when every package of the module is. The fields of a type declared there are written
//     from outside too when a package that can be imported hands the type out, or names it by an alias.
//   - Dart: another package imports only what is under lib/ (package:). A library under bin/, web/ or test/ is not
//     importable so. Every library under lib/, also under lib/src/, is: that it is private there is a convention.
type outward struct {
	// mains are the Go packages that have a main, apart the Dart libraries that no other package can import, and
	// moduleOnly the Go structs that only their module is handed (ir.TypeInfo.ModuleOnly).
	mains, apart, moduleOnly map[string]bool
	// whole are the Go modules of which every package was read, with all of its code.
	whole []string
}

func newOutward(p *sg.Program) *outward {
	o := &outward{mains: map[string]bool{}, apart: map[string]bool{}, moduleOnly: map[string]bool{}}
	if !codeMissing(p.IR) {
		o.whole = p.IR.WholeModules
		for _, t := range p.IR.Types {
			if t.ModuleOnly {
				o.moduleOnly[string(t.ID)] = true
			}
		}
	}
	for _, f := range p.Funcs {
		switch ir.LangOf(ir.FuncID(f.ID)) {
		case ir.LangGo:
			// (the initializer of a package is an entry too, and runs in a library)
			if f.Entry && !f.Init && strings.HasSuffix(f.ID, ".main") {
				o.mains[goPackage(f.ID)] = true
			}
		case ir.LangDart:
			if lib := dartLibrary(f.ID); strings.HasPrefix(lib, "file:") && outsideLib(f.Pos.File) {
				o.apart[lib] = true
			}
		}
	}
	return o
}

// codeMissing says that code of the program is not in the analysis: a function or a package was left out, or a file was
// read from a broken tree.
func codeMissing(p *ir.Program) bool {
	return slices.ContainsFunc(p.LoadErrors, func(e ir.LoadError) bool { return e.Unread }) ||
		slices.ContainsFunc(p.FnSkipped, func(f ir.FnSkipped) bool { return !f.Dependency })
}

// calls says whether code outside the analysis can call the function by its name.
func (o *outward) calls(f *sg.Func) bool {
	if !f.Exported || f.Dep {
		return false
	}
	switch ir.LangOf(ir.FuncID(f.ID)) {
	case ir.LangGo:
		pkg := goPackage(f.ID)
		return !o.mains[pkg] && !o.internalOfWhole(pkg)
	case ir.LangDart:
		return !o.apart[dartLibrary(f.ID)]
	}
	return true
}

// writes says whether code outside the analysis may write the field of the type: the field is public (Go exports an
// upper-case name, Dart hides one that begins with "_") and the unit that declares the type is within reach. The name of
// the type does not matter: an exported function may hand out a value of an unexported one.
func (o *outward) writes(lang ir.Lang, typ, field string) bool {
	if lang == ir.LangDart {
		return !strings.HasPrefix(field, "_") && !o.apart[dartLibrary(typ)]
	}
	return token.IsExported(field) && !o.mains[goPackage(typ)] && !o.moduleOnly[typ]
}

// internalOfWhole says whether the package is under an internal/ directory of a module that was read as a whole.
func (o *outward) internalOfWhole(pkg string) bool {
	return slices.ContainsFunc(o.whole, func(module string) bool { return ir.UnderInternal(module, pkg) })
}

// goPackage is the import path of what a Go name without a receiver is declared in: "path/to/pkg.Name[...]".
func goPackage(name string) string {
	name, _, _ = strings.Cut(name, "[")
	slash := strings.LastIndexByte(name, '/') + 1
	if dot := strings.LastIndexByte(name[slash:], '.'); dot >= 0 {
		return name[:slash+dot]
	}
	return name
}

// dartLibrary is the library of a Dart function or class: "<uri>#<name>".
func dartLibrary(name string) string {
	lib, _, _ := strings.Cut(name, "#")
	return lib
}

// outsideLib says whether the file is in a directory of a package that holds what is run, not imported. A path that also
// has a lib/ is not one: without a package configuration a library of lib/ is a file: one too.
func outsideLib(file string) bool {
	dirs := strings.Split(file, "/")
	dirs = dirs[:len(dirs)-1]
	return !slices.Contains(dirs, "lib") &&
		slices.ContainsFunc(dirs, func(d string) bool { return d == "bin" || d == "web" || d == "test" })
}
