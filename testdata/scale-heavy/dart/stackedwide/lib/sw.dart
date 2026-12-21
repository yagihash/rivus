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

typedef Handler = W0 Function(W0);

Handler wrap0(Handler next) => (W0 r) => next(r);

Handler wrap1(Handler next) => (W0 r) => next(r);

Handler wrap2(Handler next) => (W0 r) => next(r);

Handler wrap3(Handler next) => (W0 r) => next(r);

Handler chain(Handler h) => wrap0(wrap1(wrap2(wrap3(h))));

// pass gives the object back as it got it; every handler calls it.
W0 pass(W0 m) => m;

W0 h0(W0 r) {
  final v = pass(r);
  sinkString(0, v.f0);
  return v;
}

W0 h1(W0 r) {
  final v = pass(r);
  sinkString(1, v.f1);
  return v;
}

W0 h2(W0 r) {
  final v = pass(r);
  sinkString(2, v.f0);
  return v;
}

W0 h3(W0 r) {
  final v = pass(r);
  sinkString(3, v.f1);
  return v;
}

W0 h4(W0 r) {
  final v = pass(r);
  sinkString(4, v.f0);
  return v;
}

W0 h5(W0 r) {
  final v = pass(r);
  sinkString(5, v.f1);
  return v;
}

W0 h6(W0 r) {
  final v = pass(r);
  sinkString(6, v.f0);
  return v;
}

W0 h7(W0 r) {
  final v = pass(r);
  sinkString(7, v.f1);
  return v;
}

W0 h8(W0 r) {
  final v = pass(r);
  sinkString(8, v.f0);
  return v;
}

W0 h9(W0 r) {
  final v = pass(r);
  sinkString(9, v.f1);
  return v;
}

// runStackedWide builds the request (the source is in two fields only) and gives it to every handler behind the wrappers.
void runStackedWide() {
  final w0 = W0();
  final w1 = W1();
  w0.n = w1;
  final w2 = W2();
  w1.n = w2;
  w0.f0 = sourceString(0);
  w2.f0 = sourceString(1);
  chain(h0)(w0);
  chain(h1)(w0);
  chain(h2)(w0);
  chain(h3)(w0);
  chain(h4)(w0);
  chain(h5)(w0);
  chain(h6)(w0);
  chain(h7)(w0);
  chain(h8)(w0);
  chain(h9)(w0);
}
