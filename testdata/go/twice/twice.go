// Package twice has chains of functions that each pass a value through the two levels after them, so that the length of the
// path grows exponentially with the depth of the chain (40 levels: about 2^30 steps; 60, the chain of g: far over it). A name that ends in G has a check of the value that returns or panics before the sink
// (guarded_by); the others have none.
package twice

import (
	"strings"

	"example.com/cases/lib"
)

type pair struct{ a, b string }

func copyPair(p pair) pair { return pair{a: f0(p.a), b: f0(p.b)} }

func plain() {
	lib.Sink(f0(lib.Source()))
}

func checkedBeforeG() {
	v := lib.Source()
	if strings.Contains(v, "..") {
		return
	}
	lib.Sink(f0(v))
}

func checkedInsideG() {
	lib.Sink(g0(lib.Source()))
}

func fields() {
	v := copyPair(pair{a: lib.Source()})
	lib.Sink(v.a)
}

func f0(s string) string  { return f1(f2(s)) }
func f1(s string) string  { return f2(f3(s)) }
func f2(s string) string  { return f3(f4(s)) }
func f3(s string) string  { return f4(f5(s)) }
func f4(s string) string  { return f5(f6(s)) }
func f5(s string) string  { return f6(f7(s)) }
func f6(s string) string  { return f7(f8(s)) }
func f7(s string) string  { return f8(f9(s)) }
func f8(s string) string  { return f9(f10(s)) }
func f9(s string) string  { return f10(f11(s)) }
func f10(s string) string { return f11(f12(s)) }
func f11(s string) string { return f12(f13(s)) }
func f12(s string) string { return f13(f14(s)) }
func f13(s string) string { return f14(f15(s)) }
func f14(s string) string { return f15(f16(s)) }
func f15(s string) string { return f16(f17(s)) }
func f16(s string) string { return f17(f18(s)) }
func f17(s string) string { return f18(f19(s)) }
func f18(s string) string { return f19(f20(s)) }
func f19(s string) string { return f20(f21(s)) }
func f20(s string) string { return f21(f22(s)) }
func f21(s string) string { return f22(f23(s)) }
func f22(s string) string { return f23(f24(s)) }
func f23(s string) string { return f24(f25(s)) }
func f24(s string) string { return f25(f26(s)) }
func f25(s string) string { return f26(f27(s)) }
func f26(s string) string { return f27(f28(s)) }
func f27(s string) string { return f28(f29(s)) }
func f28(s string) string { return f29(f30(s)) }
func f29(s string) string { return f30(f31(s)) }
func f30(s string) string { return f31(f32(s)) }
func f31(s string) string { return f32(f33(s)) }
func f32(s string) string { return f33(f34(s)) }
func f33(s string) string { return f34(f35(s)) }
func f34(s string) string { return f35(f36(s)) }
func f35(s string) string { return f36(f37(s)) }
func f36(s string) string { return f37(f38(s)) }
func f37(s string) string { return f38(f39(s)) }
func f38(s string) string { return f39(f40(s)) }
func f39(s string) string { return f40(f41(s)) }
func f40(s string) string { return s }
func f41(s string) string { return s }

func g0(s string) string  { return g1(g2(s)) }
func g1(s string) string  { return g2(g3(s)) }
func g2(s string) string  { return g3(g4(s)) }
func g3(s string) string  { return g4(g5(s)) }
func g4(s string) string  { return g5(g6(s)) }
func g5(s string) string  { return g6(g7(s)) }
func g6(s string) string  { return g7(g8(s)) }
func g7(s string) string  { return g8(g9(s)) }
func g8(s string) string  { return g9(g10(s)) }
func g9(s string) string  { return g10(g11(s)) }
func g10(s string) string { return g11(g12(s)) }
func g11(s string) string { return g12(g13(s)) }
func g12(s string) string { return g13(g14(s)) }
func g13(s string) string { return g14(g15(s)) }
func g14(s string) string { return g15(g16(s)) }
func g15(s string) string { return g16(g17(s)) }
func g16(s string) string { return g17(g18(s)) }
func g17(s string) string { return g18(g19(s)) }
func g18(s string) string { return g19(g20(s)) }
func g19(s string) string { return g20(g21(s)) }
func g20(s string) string { return g21(g22(s)) }
func g21(s string) string { return g22(g23(s)) }
func g22(s string) string { return g23(g24(s)) }
func g23(s string) string { return g24(g25(s)) }
func g24(s string) string { return g25(g26(s)) }
func g25(s string) string { return g26(g27(s)) }
func g26(s string) string { return g27(g28(s)) }
func g27(s string) string { return g28(g29(s)) }
func g28(s string) string { return g29(g30(s)) }
func g29(s string) string { return g30(g31(s)) }
func g30(s string) string {
	if strings.Contains(s, "..") {
		panic("bad")
	}
	return g31(g32(s))
}
func g31(s string) string { return g32(g33(s)) }
func g32(s string) string { return g33(g34(s)) }
func g33(s string) string { return g34(g35(s)) }
func g34(s string) string { return g35(g36(s)) }
func g35(s string) string { return g36(g37(s)) }
func g36(s string) string { return g37(g38(s)) }
func g37(s string) string { return g38(g39(s)) }
func g38(s string) string { return g39(g40(s)) }
func g39(s string) string { return g40(g41(s)) }
func g40(s string) string { return g41(g42(s)) }
func g41(s string) string { return g42(g43(s)) }
func g42(s string) string { return g43(g44(s)) }
func g43(s string) string { return g44(g45(s)) }
func g44(s string) string { return g45(g46(s)) }
func g45(s string) string { return g46(g47(s)) }
func g46(s string) string { return g47(g48(s)) }
func g47(s string) string { return g48(g49(s)) }
func g48(s string) string { return g49(g50(s)) }
func g49(s string) string { return g50(g51(s)) }
func g50(s string) string { return g51(g52(s)) }
func g51(s string) string { return g52(g53(s)) }
func g52(s string) string { return g53(g54(s)) }
func g53(s string) string { return g54(g55(s)) }
func g54(s string) string { return g55(g56(s)) }
func g55(s string) string { return g56(g57(s)) }
func g56(s string) string { return g57(g58(s)) }
func g57(s string) string { return g58(g59(s)) }
func g58(s string) string { return g59(g60(s)) }
func g59(s string) string { return g60(g61(s)) }
func g60(s string) string { return s }
func g61(s string) string { return s }
