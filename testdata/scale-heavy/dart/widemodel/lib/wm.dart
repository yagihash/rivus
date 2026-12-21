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

// pass gives the object back as it got it; next passes it on to pass. Every caller below calls next.
W0 pass(W0 m) => m;

W0 next(W0 m) => pass(m);

void use0(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f1);
}

void use1(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f1);
}

void use2(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f1);
}

void use3(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f1);
}

void use4(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f1);
}

void use5(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f1);
}

void use6(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f1);
}

void use7(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f1);
}

void use8(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f1);
}

void use9(W0 m) {
  final r = next(m);
  sinkString(0, r.f0);
  sinkString(1, r.f1);
}

// runWideModel builds the object (the source is in two fields only) and hands it to every caller.
void runWideModel() {
  final w0 = W0();
  final w1 = W1();
  w0.n = w1;
  final w2 = W2();
  w1.n = w2;
  w0.f0 = sourceString(0);
  w2.f0 = sourceString(1);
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
