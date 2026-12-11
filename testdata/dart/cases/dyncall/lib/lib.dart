// Calls that name no function: a method of a `dynamic` value (`d.m(x)`), a function value held in a `dynamic` (`f(x)`) and
// `Function.apply(f, [x])`. The callee holds the sink (`...F`, `...C`) or only returns what it is given (`...Ret...`). A function
// whose name ends in F has a flow that is found; one that ends in C has none; one that ends in MissF has a flow that rivus does not
// find yet (KNOWN MISS: the test pins that there is no finding); one that ends in FpC has no flow but is reported now (KNOWN FALSE
// POSITIVE: the test pins that there is a finding). Why, in the IR (cmd/rivus/dart_dyncall_test.go pins it): the extractor lowers
// `d.m(x)` to dart:core#dynamic.invoke, which does not carry the name `m` and has no
// candidates, so no edge reaches `m` and what it returns is taken to come from the arguments; `Function.apply` has a model (calls
// of arg0 with the elements of arg1 and the values of arg2), so the function it is given is called with an implicit std-callback
// edge, and what it returns is what the call returns.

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

void sinkNamed({String s = ''}) {
  sink(s);
}

void sinkMixed(String p, {String s = ''}) {
  sink(s);
}

String retNamed({String s = ''}) => s;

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

// Function.apply: the flow is found, and the call graph has an implicit edge from the call to the function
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

// the callee returns a constant, and the model says the call returns what the callee returns
void applyRetC() {
  sink(Function.apply(fixedFn, [source()]) as String);
}

// namedArguments: a value in the map reaches the named parameter (the model gives arg2[] to parameter 0 and 1)
void applyNamedF() {
  Function.apply(sinkNamed, [], {#s: source()});
}

void applyMixedF() {
  Function.apply(sinkMixed, ['p'], {#s: source()});
}

void applyNamedRetF() {
  sink(Function.apply(retNamed, [], {#s: source()}) as String);
}

// the positional list is not a literal: it is held in a variable
void applyVarF() {
  final args = [source()];
  Function.apply(sinkFn, args);
}

void sinkThird(String a, String b, {String s = ''}) {
  sink(s);
}

void dropThird(String a, String b, {String s = ''}) {
  sink('constant');
}

// a named argument after two positional ones reaches parameter 2
void applyThirdNamedF() {
  Function.apply(sinkThird, ['a', 'b'], {#s: source()});
}

void applyThirdNamedC() {
  Function.apply(dropThird, ['a', 'b'], {#s: source()});
}

// the positional list is a spread
void applySpreadF() {
  final xs = [source()];
  Function.apply(sinkFn, [...xs]);
}

void applySpreadC() {
  final xs = [source()];
  Function.apply(dropFn, [...xs]);
}
