// Chains of functions that each pass a value through the two levels after them, so that the length of the path grows
// exponentially with the depth of the chain (40 levels: about 2^30 steps; 60, the chain of g: far over it). A function whose name ends in G has a check of the value that returns or throws before the sink
// (Finding.GuardedBy); the others have none (cmd/rivus/twice_test.go).
import 'dart:io';

import 'package:shelf/shelf.dart';

class Pair {
  final String a;
  final String b;
  Pair(this.a, this.b);
}

Pair copyPair(Pair p) => Pair(f0(p.a), f0(p.b));

Object plain(Request req) => File(f0(req.url.queryParameters['name']!));

Object? checkedBeforeG(Request req) {
  final v = req.url.queryParameters['name']!;
  if (v.contains('..')) return null;
  return File(f0(v));
}

Object checkedInsideG(Request req) => File(g0(req.url.queryParameters['name']!));

Object fields(Request req) {
  final v = copyPair(Pair(req.url.queryParameters['name']!, ''));
  return File(v.a);
}

String f0(String s) => f1(f2(s));
String f1(String s) => f2(f3(s));
String f2(String s) => f3(f4(s));
String f3(String s) => f4(f5(s));
String f4(String s) => f5(f6(s));
String f5(String s) => f6(f7(s));
String f6(String s) => f7(f8(s));
String f7(String s) => f8(f9(s));
String f8(String s) => f9(f10(s));
String f9(String s) => f10(f11(s));
String f10(String s) => f11(f12(s));
String f11(String s) => f12(f13(s));
String f12(String s) => f13(f14(s));
String f13(String s) => f14(f15(s));
String f14(String s) => f15(f16(s));
String f15(String s) => f16(f17(s));
String f16(String s) => f17(f18(s));
String f17(String s) => f18(f19(s));
String f18(String s) => f19(f20(s));
String f19(String s) => f20(f21(s));
String f20(String s) => f21(f22(s));
String f21(String s) => f22(f23(s));
String f22(String s) => f23(f24(s));
String f23(String s) => f24(f25(s));
String f24(String s) => f25(f26(s));
String f25(String s) => f26(f27(s));
String f26(String s) => f27(f28(s));
String f27(String s) => f28(f29(s));
String f28(String s) => f29(f30(s));
String f29(String s) => f30(f31(s));
String f30(String s) => f31(f32(s));
String f31(String s) => f32(f33(s));
String f32(String s) => f33(f34(s));
String f33(String s) => f34(f35(s));
String f34(String s) => f35(f36(s));
String f35(String s) => f36(f37(s));
String f36(String s) => f37(f38(s));
String f37(String s) => f38(f39(s));
String f38(String s) => f39(f40(s));
String f39(String s) => f40(f41(s));
String f40(String s) => s;
String f41(String s) => s;

String g0(String s) => g1(g2(s));
String g1(String s) => g2(g3(s));
String g2(String s) => g3(g4(s));
String g3(String s) => g4(g5(s));
String g4(String s) => g5(g6(s));
String g5(String s) => g6(g7(s));
String g6(String s) => g7(g8(s));
String g7(String s) => g8(g9(s));
String g8(String s) => g9(g10(s));
String g9(String s) => g10(g11(s));
String g10(String s) => g11(g12(s));
String g11(String s) => g12(g13(s));
String g12(String s) => g13(g14(s));
String g13(String s) => g14(g15(s));
String g14(String s) => g15(g16(s));
String g15(String s) => g16(g17(s));
String g16(String s) => g17(g18(s));
String g17(String s) => g18(g19(s));
String g18(String s) => g19(g20(s));
String g19(String s) => g20(g21(s));
String g20(String s) => g21(g22(s));
String g21(String s) => g22(g23(s));
String g22(String s) => g23(g24(s));
String g23(String s) => g24(g25(s));
String g24(String s) => g25(g26(s));
String g25(String s) => g26(g27(s));
String g26(String s) => g27(g28(s));
String g27(String s) => g28(g29(s));
String g28(String s) => g29(g30(s));
String g29(String s) => g30(g31(s));
String g30(String s) {
  if (s.contains('..')) {
    throw ArgumentError('bad name');
  }
  return g31(g32(s));
}
String g31(String s) => g32(g33(s));
String g32(String s) => g33(g34(s));
String g33(String s) => g34(g35(s));
String g34(String s) => g35(g36(s));
String g35(String s) => g36(g37(s));
String g36(String s) => g37(g38(s));
String g37(String s) => g38(g39(s));
String g38(String s) => g39(g40(s));
String g39(String s) => g40(g41(s));
String g40(String s) => g41(g42(s));
String g41(String s) => g42(g43(s));
String g42(String s) => g43(g44(s));
String g43(String s) => g44(g45(s));
String g44(String s) => g45(g46(s));
String g45(String s) => g46(g47(s));
String g46(String s) => g47(g48(s));
String g47(String s) => g48(g49(s));
String g48(String s) => g49(g50(s));
String g49(String s) => g50(g51(s));
String g50(String s) => g51(g52(s));
String g51(String s) => g52(g53(s));
String g52(String s) => g53(g54(s));
String g53(String s) => g54(g55(s));
String g54(String s) => g55(g56(s));
String g55(String s) => g56(g57(s));
String g56(String s) => g57(g58(s));
String g57(String s) => g58(g59(s));
String g58(String s) => g59(g60(s));
String g59(String s) => g60(g61(s));
String g60(String s) => s;
String g61(String s) => s;
