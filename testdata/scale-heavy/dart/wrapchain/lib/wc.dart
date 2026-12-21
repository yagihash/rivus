import 'bench.dart';

class Req {
  String q;
  Req(this.q);
}

typedef Handler = String Function(Req);

// wrap0 calls the next step, which it is given as a function value.
Handler wrap0(Handler next) => (Req r) => next(r);

// wrap1 calls the next step, which it is given as a function value.
Handler wrap1(Handler next) => (Req r) => next(r);

// wrap2 calls the next step, which it is given as a function value.
Handler wrap2(Handler next) => (Req r) => next(r);

// wrap3 calls the next step, which it is given as a function value.
Handler wrap3(Handler next) => (Req r) => next(r);

Handler chain(Handler h) => wrap0(wrap1(wrap2(wrap3(h))));

String h0(Req r) {
  sinkString(0, r.q);
  return r.q;
}

String h1(Req r) => 'h1';

String h2(Req r) {
  sinkString(0, r.q);
  return r.q;
}

String h3(Req r) => 'h3';

String h4(Req r) {
  sinkString(0, r.q);
  return r.q;
}

String h5(Req r) => 'h5';

String h6(Req r) {
  sinkString(0, r.q);
  return r.q;
}

String h7(Req r) => 'h7';

String h8(Req r) {
  sinkString(0, r.q);
  return r.q;
}

String h9(Req r) => 'h9';

// runWrapChain gives the request, which is the source, to every handler behind the wrappers.
void runWrapChain() {
  final r = Req(sourceString(0));
  chain(h0)(r);
  chain(h1)(r);
  chain(h2)(r);
  chain(h3)(r);
  chain(h4)(r);
  chain(h5)(r);
  chain(h6)(r);
  chain(h7)(r);
  chain(h8)(r);
  chain(h9)(r);
}
