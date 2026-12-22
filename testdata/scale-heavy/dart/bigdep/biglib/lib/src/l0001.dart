import '../biglib.dart';

Expr0? fold0(Expr0? e) {
  if (e == null) {
    return null;
  }
  final l = e.l, r = e.r;
  if (e.kind == 1 && l != null && r != null && l.kind == 0 && r.kind == 0) {
    return Expr0(val: l.val + r.val);
  }
  return Expr0(kind: e.kind, val: e.val, l: fold0(l), r: fold0(r));
}

int pass0(int x) {
  int id(int v) => v;
  return id(x);
}

String s_pass0(String x) {
  String id(String v) => v;
  return id(x);
}

int store1(int x) {
  final st = <int>[];
  while (st.length < 2) {
    st.add(x);
  }
  return st.last;
}

String s_store1(String x) {
  final st = <String>[];
  while (st.length < 2) {
    st.add(x);
  }
  return st.last;
}

void cb2(int x, void Function(int) f) {
  int id(int v) => v;
  f(id(x));
}

void s_cb2(String x, void Function(String) f) {
  String id(String v) => v;
  f(id(x));
}

int drop3(int _) {
  return 13;
}

String s_drop3(String _) {
  return 'k3';
}
