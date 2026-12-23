package sg

import "github.com/yagihash/rivus/internal/ir"

// IsNull reports whether v is null (nil) for certain: the constant, also through copies, conversions and a φ all of whose
// values are. A value the function cannot tell (a parameter, a result of a call, something read from memory) is not.
// In Rust the nil constant also stands for the constants that the extractor does not read, so it says nothing there: what
// is null is an Option that nothing is stored in (noneOption).
func IsNull(v *Value) bool {
	if v == nil || v.Func == nil {
		return false
	}
	if ir.LangOf(ir.FuncID(v.Func.ID)) == ir.LangRust {
		return noneOption(v)
	}
	seen := map[*Value]bool{}
	var walk func(v *Value) bool
	walk = func(v *Value) bool {
		if v == nil {
			return false
		}
		v = Unboxed(v)
		if seen[v] {
			return true
		}
		seen[v] = true
		switch v.Kind {
		case KConst:
			return v.Const == nil || v.Const.Kind == ir.ConstNil
		case KPhi:
			if v.Instr == nil || len(v.Instr.Args) == 0 {
				return false
			}
			for _, a := range v.Instr.Args {
				if !walk(a) {
					return false
				}
			}
			return true
		case KResult:
			in := v.Instr
			if in == nil || in.IR == nil || len(in.Args) != 1 {
				return false
			}
			switch {
			case in.Op == ir.OpCopy && !in.IR.View:
				return walk(in.Args[0])
			case in.Op == ir.OpConvert && v.Class == ir.ClassFunc && in.Args[0].Class == ir.ClassFunc:
				return walk(in.Args[0])
			}
		}
		return false
	}
	return walk(v)
}

// noneOption reports whether v is a None that is made where it is passed: an Option that is allocated, that no field is
// stored into (Some stores its payload) and that one call is all that uses (a `&mut` of it given elsewhere could fill it).
func noneOption(v *Value) bool {
	if v.Kind != KResult || v.Instr == nil || v.Instr.Op != ir.OpAlloc || (v.Type != "std::option::Option" && v.Type != "core::option::Option") {
		return false
	}
	var user *Instr
	for _, b := range v.Func.Blocks {
		for _, in := range b.Instrs {
			for _, a := range in.Args {
				if a != v {
					continue
				}
				if in.Op != ir.OpCall || user != nil && user != in {
					return false
				}
				user = in
			}
		}
	}
	return user != nil
}
