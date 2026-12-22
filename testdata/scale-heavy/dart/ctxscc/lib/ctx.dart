import 'bench.dart';
import 'u0000.dart';

class Ctx {
  Set<int> a0 = <int>{};
  Set<int> a1 = <int>{};
  Set<int> a2 = <int>{};
  Set<int> a3 = <int>{};
  Set<int> a4 = <int>{};
  Set<int> a5 = <int>{};
  Set<int> a6 = <int>{};
  Set<int> a7 = <int>{};
  Set<int> w = <int>{};
  Set<int> spare = <int>{};
}

void each(int times, void Function(int) body) {
  for (var i = 0; i < times; i++) {
    body(i);
  }
}

int sum(Set<int> s) {
  var t = 0;
  for (final v in s) {
    t += v;
  }
  return t;
}

void drive() {
  final c = Ctx();
  c.a0.add(source(0));
  c.a1.add(source(1));
  c.a2.add(source(2));
  c.a3.add(source(3));
  c.a4.add(source(4));
  c.a5.add(source(5));
  c.a6.add(source(6));
  c.a7.add(source(7));
  c.w.add(source(8));
  c.w = <int>{1};
  for (var r = 0; r < 8; r++) {
    f0(c, 12);
  }
  sink(0, sum(c.a0));
  sink(1, sum(c.a1));
  sink(2, sum(c.a2));
  sink(3, sum(c.a3));
  sink(4, sum(c.a4));
  sink(5, sum(c.a5));
  sink(6, sum(c.a6));
  sink(7, sum(c.a7));
  sink(8, sum(c.w));
  sink(9, sum(c.spare));
}

class S_Ctx {
  Set<String> a0 = <String>{};
  Set<String> a1 = <String>{};
  Set<String> a2 = <String>{};
  Set<String> a3 = <String>{};
  Set<String> a4 = <String>{};
  Set<String> a5 = <String>{};
  Set<String> a6 = <String>{};
  Set<String> a7 = <String>{};
  Set<String> w = <String>{};
  Set<String> spare = <String>{};
}

void s_each(int times, void Function(int) body) {
  for (var i = 0; i < times; i++) {
    body(i);
  }
}

String s_join(Set<String> s) {
  return (s.toList()..sort()).join();
}

void s_drive() {
  final c = S_Ctx();
  c.a0.add(sourceString(0));
  c.a1.add(sourceString(1));
  c.a2.add(sourceString(2));
  c.a3.add(sourceString(3));
  c.a4.add(sourceString(4));
  c.a5.add(sourceString(5));
  c.a6.add(sourceString(6));
  c.a7.add(sourceString(7));
  c.w.add(sourceString(8));
  c.w = <String>{'a'};
  for (var r = 0; r < 8; r++) {
    s_f0(c, 12);
  }
  sinkString(0, s_join(c.a0));
  sinkString(1, s_join(c.a1));
  sinkString(2, s_join(c.a2));
  sinkString(3, s_join(c.a3));
  sinkString(4, s_join(c.a4));
  sinkString(5, s_join(c.a5));
  sinkString(6, s_join(c.a6));
  sinkString(7, s_join(c.a7));
  sinkString(8, s_join(c.w));
  sinkString(9, s_join(c.spare));
}
