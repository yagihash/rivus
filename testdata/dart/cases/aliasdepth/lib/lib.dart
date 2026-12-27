String source() => 'x';

void sink(String s) {}

class M {
  String text = '';
}

// A field of a field is two steps: `a.f.d` is /f/*/d.
class T {
  M d = M();
}

class S {
  T t = T();
}

class R {
  S s = S();
}

class Q {
  R r = R();
}

class P {
  Q q = Q();
}

class O {
  P p = P();
}

class N {
  O o = O();
}

class K {
  N n = N();
}

// 9 steps from the parameter: within the limit, the write after the call reaches what was stored.
void link(Q a, M m) {
  a.r.s.t.d = m;
}

void nearF() {
  final a = Q(), m = M();
  link(a, m);
  a.r.s.t.d.text = source();
  sink(m.text);
}

// Each call puts more steps before the place that the callee gives, up to more than the limit.
void end(T t, M m) {
  t.d = m;
}

void up1(R r, M m) {
  end(r.s.t, m);
}

void up2(P p, M m) {
  up1(p.q.r, m);
}

void up3(K k, M m) {
  up2(k.n.o.p, m);
}

void deep() {
  final k = K(), m = M();
  up3(k, m);
  k.n.o.p.q.r.s.t.d.text = source();
  sink(m.text);
}

// Two objects that point at each other: each pass of the recursion gives a place one turn longer.
class A {
  late B b;
  M m = M();
}

class B {
  late A a;
}

void turn(A x, M m, int n) {
  if (n == 0) {
    x.m = m;
    return;
  }
  turn(x.b.a, m, n - 1);
}

void circleF() {
  final a = A(), b = B(), m = M();
  a.b = b;
  b.a = a;
  turn(a, m, 3);
  a.m.text = source();
  sink(m.text);
}
