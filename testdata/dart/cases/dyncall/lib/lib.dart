// Calls that name no function: a method of a `dynamic` value (`d.m(x)`), a function value held in a `dynamic` (`f(x)`) and
// `Function.apply(f, [x])`. The callee holds the sink (`...F`, `...C`) or only returns what it is given (`...Ret...`). A function
// whose name ends in F has a flow that is found; one that ends in C has none; one that ends in MissF has a flow that rivus does not
// find yet (KNOWN MISS: the test pins that there is no finding); one that ends in FpC has no flow but is reported now (KNOWN FALSE
// POSITIVE: the test pins that there is a finding). Why, in the IR (cmd/rivus/dart_dyncall_test.go pins it): the extractor lowers
// `d.m(x)` to dart:core#dynamic.invoke, which does not carry the name `m` and has no candidates, so no edge reaches `m` and what it
// returns is taken to come from the arguments; `Function.apply` has no model, so the function it is given is taken to be called by
// it (assumed_call, with unmodeled_library_call) without an edge in the call graph.

String source() => 'tainted';
void sink(String s) {}

class Holder {
  void sinkIt(String s) {
    sink(s);
  }

  void drop(String s) {
    sink('constant');
  }

  String same(String s) => s;
  String fixed(String s) => 'constant';
}

void sinkFn(String s) {
  sink(s);
}

void dropFn(String s) {
  sink('constant');
}

String sameFn(String s) => s;
String fixedFn(String s) => 'constant';

// a method of a dynamic receiver, the sink is in the callee
void dynCallMissF() {
  dynamic d = Holder();
  d.sinkIt(source());
}

void dynCallC() {
  dynamic d = Holder();
  d.drop(source());
}

// the same through a receiver whose type is known
void typedCallF() {
  final h = Holder();
  h.sinkIt(source());
}

void typedCallC() {
  final h = Holder();
  h.drop(source());
}

// a function value held in a dynamic: the call is of a value, and is followed
void dynFnF() {
  dynamic f = sinkFn;
  f(source());
}

void dynFnC() {
  dynamic f = dropFn;
  f(source());
}

// Function.apply: the flow is found, with assumed_call, and the call graph has no edge from the call to the function
void applyF() {
  Function.apply(sinkFn, [source()]);
}

void applyC() {
  Function.apply(dropFn, [source()]);
}

// the return direction: the sink reads what the call returns
void dynCallRetF() {
  dynamic d = Holder();
  sink(d.same(source()));
}

// the callee returns a constant, and the result is still taken to come from the arguments
void dynCallRetFpC() {
  dynamic d = Holder();
  sink(d.fixed(source()));
}

void dynFnRetF() {
  dynamic f = sameFn;
  sink(f(source()));
}

void dynFnRetC() {
  dynamic f = fixedFn;
  sink(f(source()));
}

void applyRetF() {
  sink(Function.apply(sameFn, [source()]) as String);
}

// Function.apply has no model: what goes in comes out, so a callee that returns a constant is still reported
void applyRetFpC() {
  sink(Function.apply(fixedFn, [source()]) as String);
}
