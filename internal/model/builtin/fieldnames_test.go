package builtin_test

import (
	"fmt"
	"go/types"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
)

// The fields that the shipped rows name in `from` and `to` are trusted by the analysis: it writes them whether or not the
// program names them. So each has to be a field of the type at that position, as the standard library declares it.
func TestGoRowsNameRealFields(t *testing.T) {
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	// only the moves that are marked as those of the standard library are trusted
	trusted := func(flows []model.Flow) []model.Flow {
		return slices.DeleteFunc(slices.Clone(flows), func(f model.Flow) bool { return !f.Standard })
	}
	var rows []model.Propagator
	for _, rs := range sets {
		var of []model.Propagator
		for _, p := range rs.Propagators {
			of = append(of, model.Propagator{Symbol: p.Symbol, Flows: trusted(p.Flows), NumericFlows: trusted(p.NumericFlows)})
		}
		for _, s := range rs.Sanitizers {
			of = append(of, model.Propagator{Symbol: s.Symbol, Flows: trusted(s.Flows)})
		}
		if strings.HasPrefix(rs.Name, "rivus/go/") {
			rows = append(rows, of...)
			continue
		}
		// The types of another language cannot be looked up here. What the Dart rows throw is a FormatException, whose fields
		// are written out (sdk/lib/core/exceptions.dart).
		for _, p := range of {
			for _, f := range p.Flows {
				from, errFrom := model.ParseSource(f.From)
				to, errTo := model.ParseDest(f.To)
				known := to.FieldPath() == nil || strings.HasPrefix(rs.Name, "rivus/dart/") && to.Kind == model.SelThrow &&
					slices.Contains([]string{"message", "source", "offset"}, to.Field)
				if errFrom != nil || errTo != nil || from.FieldPath() != nil || !known {
					t.Errorf("%s: %s: %s -> %s names a field that this test cannot check", rs.Name, p.Symbol, f.From, f.To)
				}
			}
		}
	}
	checked, bad := fieldNameErrors(t, rows)
	if checked == 0 {
		t.Fatal("no shipped row names a field: the test checked nothing")
	}
	for _, b := range bad {
		t.Error(b)
	}
}

// A name that the type does not declare is told, in a source and in a destination.
func TestMisspelledFieldIsTold(t *testing.T) {
	_, bad := fieldNameErrors(t, []model.Propagator{{Symbol: "net/http.NewRequest", Flows: []model.Flow{
		{From: "arg1", To: "result0.Urll"},
		{From: "arg1", To: "result0.URL.Pathh"},
		{From: "arg1", To: "result0.URL.Path"},
	}}, {Symbol: "(*net/http.Request).Context", Flows: []model.Flow{{From: "recv.ctxx", To: "result0"}}}})
	if len(bad) != 3 {
		t.Errorf("told %d names, want 3: %q", len(bad), bad)
	}
}

// fieldNameErrors looks up every field that the flows of the rows name, and says how many it looked up and which are not there.
func fieldNameErrors(t *testing.T, rows []model.Propagator) (checked int, bad []string) {
	t.Helper()
	type named struct {
		symbol, text string
		sel          model.Selector
	}
	var all []named
	var paths []string
	for _, p := range rows {
		for _, f := range slices.Concat(p.Flows, p.NumericFlows) {
			from, errFrom := model.ParseSource(f.From)
			to, errTo := model.ParseDest(f.To)
			if errFrom != nil || errTo != nil {
				t.Fatalf("%s: %v %v", p.Symbol, errFrom, errTo)
			}
			for _, n := range []named{{p.Symbol, f.From, from}, {p.Symbol, f.To, to}} {
				if n.sel.FieldPath() == nil {
					continue
				}
				pkg, _, _, ok := goSymbol(p.Symbol)
				if !ok {
					bad = append(bad, fmt.Sprintf("%s: %s names a field, and the symbol is no function or method", p.Symbol, n.text))
					continue
				}
				all = append(all, n)
				paths = append(paths, pkg)
			}
		}
	}
	if len(all) == 0 {
		return 0, bad
	}
	slices.Sort(paths)
	byPath := loadTypes(t, packages.NeedTypes|packages.NeedName|packages.NeedExportFile, slices.Compact(paths))
	for _, n := range all {
		checked++
		pkgPath, typ, name, _ := goSymbol(n.symbol)
		pkg := byPath[pkgPath]
		if pkg == nil {
			bad = append(bad, fmt.Sprintf("%s: package %s could not be loaded", n.symbol, pkgPath))
			continue
		}
		fn := lookupFunc(pkg, typ, name)
		if fn == nil {
			bad = append(bad, fmt.Sprintf("%s: no such function", n.symbol))
			continue
		}
		at := positionType(fn.Type().(*types.Signature), n.sel)
		for _, field := range n.sel.FieldPath() {
			if at = fieldType(at, field); at == nil {
				bad = append(bad, fmt.Sprintf("%s: %s: there is no field %s", n.symbol, n.text, field))
				break
			}
		}
	}
	return checked, bad
}

// positionType is the type of the position of the signature that the selector names, and nil where there is none.
func positionType(sig *types.Signature, sel model.Selector) types.Type {
	switch {
	case sel.Kind == model.SelRecv && sig.Recv() != nil:
		return sig.Recv().Type()
	case sel.Kind == model.SelArg && sel.Index < sig.Params().Len():
		return sig.Params().At(sel.Index).Type()
	case sel.Kind == model.SelResult && sel.Index < sig.Results().Len():
		return sig.Results().At(sel.Index).Type()
	}
	return nil
}

// fieldType is the type of the field of that name of what t is, holds or points to, and nil where it declares none.
func fieldType(t types.Type, name string) types.Type {
	for t != nil {
		switch u := t.Underlying().(type) {
		case *types.Pointer:
			t = u.Elem()
		case *types.Slice:
			t = u.Elem()
		case *types.Array:
			t = u.Elem()
		case *types.Map:
			t = u.Elem()
		case *types.Struct:
			for f := range u.Fields() {
				if f.Name() == name {
					return f.Type()
				}
			}
			return nil
		default:
			return nil
		}
	}
	return nil
}
