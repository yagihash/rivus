import '../biglib.dart';

class Expr0 {
  int kind;
  int val;
  Expr0? l;
  Expr0? r;
  Expr0({this.kind = 0, this.val = 0, this.l, this.r});
}

abstract class Visitor0 {
  int lit(int v);
  int bin(int a, int b);
}

int accept0(Expr0? e, Visitor0 v) {
  if (e == null) {
    return 2;
  }
  if (e.kind == 0) {
    return v.lit(e.val);
  }
  return v.bin(accept0(e.l, v), accept0(e.r, v));
}

int walk0(Expr0? e, int Function(int) f) {
  if (e == null) {
    return 0;
  }
  return f(e.val) + walk0(e.l, f) + walk0(e.r, f);
}

int eval0(Expr0? e) {
  if (e == null) {
    return 0;
  }
  switch (e.kind) {
    case 0:
      return e.val;
    case 1:
      return eval0(e.l) + eval0(e.r);
  }
  return eval0(e.l) * eval0(e.r) % 2;
}

int depth0(Expr0? e) {
  if (e == null) {
    return 0;
  }
  var l = depth0(e.l);
  final r = depth0(e.r);
  if (l < r) {
    l = r;
  }
  return l + 1;
}

int count0(Expr0? e) {
  var n = walk0(e, (_) => 1);
  if (n > 2) {
    n = 2;
  }
  return n;
}
