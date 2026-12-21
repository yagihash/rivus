import 'bench.dart';

class W0 {
  String f0 = '';
  String f1 = '';
  String f2 = '';
  String f3 = '';
  String f4 = '';
  String f5 = '';
  String f6 = '';
  String f7 = '';
  W1? n;
}

class W1 {
  String f0 = '';
  String f1 = '';
  String f2 = '';
  String f3 = '';
  String f4 = '';
  String f5 = '';
  String f6 = '';
  String f7 = '';
  W2? n;
}

class W2 {
  String f0 = '';
  String f1 = '';
  String f2 = '';
  String f3 = '';
  String f4 = '';
  String f5 = '';
  String f6 = '';
  String f7 = '';
}

// pass gives the object back as it got it.
W0 pass(W0 m) => m;

W0 step0(W0 m) {
  final c = W0();
  c.f0 = m.f0;
  c.f1 = m.f1;
  c.f2 = m.f2;
  c.f3 = m.f3;
  c.f4 = m.f4;
  c.f5 = m.f5;
  c.f6 = m.f6;
  c.f7 = m.f7;
  c.n = m.n;
  return step1(c);
}

W0 step1(W0 m) {
  final c = W0();
  c.f0 = m.f0;
  c.f1 = m.f1;
  c.f2 = m.f2;
  c.f3 = m.f3;
  c.f4 = m.f4;
  c.f5 = m.f5;
  c.f6 = m.f6;
  c.f7 = m.f7;
  c.n = m.n;
  return step2(c);
}

W0 step2(W0 m) => pass(m);

// next passes the object on. Every caller below calls next.
W0 next(W0 m) => step0(m);

void use0(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f2);
}

void use1(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f2);
}

void use2(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f2);
}

void use3(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f2);
}

void use4(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f2);
}

void use5(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f2);
}

void use6(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f2);
}

void use7(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f2);
}

void use8(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f2);
}

void use9(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f2);
}

// runWideModel builds the object (the source is in a few fields only) and hands it to every caller.
void runWideModel() {
  final w0 = W0();
  final w1 = W1();
  w0.n = w1;
  final w2 = W2();
  w1.n = w2;
  w0.f0 = sourceString(0);
  w0.f1 = sourceString(0);
  w2.f0 = sourceString(1);
  w2.f1 = sourceString(1);
  use0(w0);
  use1(w0);
  use2(w0);
  use3(w0);
  use4(w0);
  use5(w0);
  use6(w0);
  use7(w0);
  use8(w0);
  use9(w0);
}
