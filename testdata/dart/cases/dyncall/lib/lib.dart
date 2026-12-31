// Calls that name no function: a method of a `dynamic` value (`d.m(x)`), a function value held in a `dynamic` (`f(x)`) and
// `Function.apply(f, [x])`. The callee holds the sink (`...F`, `...C`) or only returns what it is given (`...Ret...`). A function
// whose name ends in F has a flow that is found; one that ends in C has none; one that ends in MissF has a flow that rivus does not
// find yet (KNOWN MISS: the test pins that there is no finding); one that ends in FpC has no flow but is reported now (KNOWN FALSE
// POSITIVE: the test pins that there is a finding). Why, in the IR (cmd/rivus/dart_dyncall_test.go pins it): the extractor lowers
// `d.m(x)` to a call of kind dynamic whose candidates are every method named `m` of the program that takes those arguments (the
// receiver's class is not known), so an edge reaches each of them and what it returns is what they return; a name that no method has is a
// dart:core#dynamic.invoke, which has no candidate and whose result is taken to come from the arguments; `Function.apply` has a model (calls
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
void dynCallF() {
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

// the callee returns a constant, and the result is not taken to come from the arguments
void dynCallRetC() {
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

// a name that no method of the program has: nothing to call, the result is taken to come from the arguments
void dynUnknownRetF() {
  dynamic d = Holder();
  sink(d.noSuchMethodHere(source()));
}

class Named {
  void sinkNamedArg(String p, {String s = ''}) {
    sink(s);
  }

  void dropNamedArg(String p, {String s = ''}) {
    sink('constant');
  }
}

// a named argument of a dynamic call reaches the named parameter of the candidate
void dynNamedF() {
  dynamic d = Named();
  d.sinkNamedArg('p', s: source());
}

void dynNamedC() {
  dynamic d = Named();
  d.dropNamedArg('p', s: source());
}

// a method that takes other arguments than the call passes is not a candidate: no flow reaches its sink
class Arity {
  void takesTwo(String a, String b) {
    sink(a);
  }
}

void dynArityC() {
  dynamic d = Arity();
  d.takesTwo(source());
}

class DupA {
  String dup(String s) => s;
}

class DupB {
  String dup(String s) => 'constant';
}

void dynDupRetF() {
  dynamic d = DupA();
  sink(d.dup(source()));
}

// the receiver is a DupB, and DupB is what d held before it became dynamic: DupA.dup is not a candidate
void dynDupRetC() {
  dynamic d = DupB();
  sink(d.dup(source()));
}

// The class that the receiver was before it became dynamic narrows the candidates: a method of the same name in another
// class is not reached, and an unknown receiver (a parameter) still reaches every one of them.
class Quiet {
  void put(String s) {
    sink('constant');
  }
}

class Loud2 {
  void put(String s) {
    sink(s);
  }
}

// the only value in d is a Quiet: Loud2.put is not a candidate
void narrowedPutC() {
  dynamic d = Quiet();
  d.put(source());
}

// d holds a Quiet or a Loud2: both are candidates
void twoClassesF(bool b) {
  dynamic d = Quiet();
  if (b) d = Loud2();
  d.put(source());
}

// nothing says what the parameter is: every method of the name is a candidate
void unknownF(dynamic d) {
  d.put(source());
}

// `as dynamic` keeps the static type of what it is applied to
void castNarrowedC() {
  final q = Quiet();
  (q as dynamic).put(source());
}

// a subtype that takes the method from a mixin, not from a supertype of the receiver's type: the mixin's method is run
class MixBase {
  void mix(String s) {
    sink('constant');
  }
}

mixin MixM {
  void mix(String s) {
    sink(s);
  }
}

class MixD extends MixBase with MixM {}

void mixinSubtypeF(MixBase b) {
  dynamic d = b;
  d.mix(source());
}

// `d++` writes d with what an operator returns: the class is not known, so every method of the name is a candidate
void incrementedF() {
  dynamic d = Quiet();
  d++;
  d.put(source());
}

// The receiver may be a value of the SDK: a method of the project that has the name of an SDK method is a candidate, and the call
// is also a dart:core#dynamic.invoke (the result is made of the receiver and the arguments), so the flow from the receiver is not cut.
class Padder {
  String padLeft(dynamic n) => 'constant';
}

dynamic unknownValue(dynamic x) => x;

void sdkReceiverRetF() {
  sink(unknownValue(source()).padLeft(3));
}

// the receiver was a Padder before it became dynamic: it is not a value of the SDK, and the result is what the candidate returns (a constant), not made of the argument by a model
void knownReceiverRetC() {
  dynamic d = Padder();
  sink(d.padLeft(source()));
}

// the named arguments of the call are a subset of the named parameters of the candidate, in whatever place the parameters are
class SubsetNamed {
  void sinkS(String p, {String a = '', String s = ''}) {
    sink(s);
  }

  void sinkA(String p, {String a = '', String s = ''}) {
    sink(a);
  }
}

void namedSubsetF() {
  dynamic d = SubsetNamed();
  d.sinkS('p', s: source());
}

void namedSubsetC() {
  dynamic d = SubsetNamed();
  d.sinkA('p', s: source());
}

// the value of an extension type is of its representation type at run time: that class's method is what runs
extension type const Rep(Loud2 v) {}

void extensionTypeF() {
  dynamic d = Rep(Loud2());
  d.put(source());
}

// an extension type whose representation type is not a class (a function type) says nothing of the receiver's class: it is not
// narrowed, and every method of the name is a candidate (Quiet.put as well as Loud2.put)
extension type const FnRep(void Function() f) {}

void extensionTypeFnF() {
  dynamic d = FnRep(() {});
  d.put(source());
}

// the representation type is a class that has no `put`: it is narrowed to it, and no method of the name is a candidate
extension type const IntRep(int v) {}

void extensionTypeIntC() {
  dynamic d = IntRep(1);
  d.put(source());
}

// the call of an unknown receiver is more than one call (the candidates', and the model's): each of them is awaited
Future<void> awaitedUnknownC(dynamic d) async {
  await d.put('constant');
}

// What a method of an unknown receiver returns is what its candidates return, or what `dynamic.invoke` says (the receiver may be a
// value of the SDK): the value is either one. Every method name below is its own, so that the candidates are the ones written here.
class Picked {
  Picked(this.v);
  final String v;
}

class ObjMaker {
  ObjMaker(this.x);
  final String x;
  Picked pickObj() => Picked(x);
  Picked pickFixed() => Picked('constant');
}

void takeObj(dynamic d) {
  sink((d.pickObj() as Picked).v);
}

// a field of the object that the method makes: the receiver as a whole is not tainted
void retObjF() {
  takeObj(ObjMaker(source()));
}

void retObjC(dynamic d) {
  sink((d.pickFixed() as Picked).v);
}

class BodySource {
  String pickSrc() => source();
  String pickConst() => 'constant';
}

// the source is in the body of the method
void retBodyF(dynamic d) {
  sink(d.pickSrc() as String);
}

void retBodyC(dynamic d) {
  sink(d.pickConst() as String);
}

class TwoA {
  String pickTwo() => source();
}

class TwoB {
  String pickTwo() => 'constant';
}

void retTwoClassesF(dynamic d) {
  sink(d.pickTwo() as String);
}

// the named arguments are laid out for each candidate: two groups of candidates are two calls, and either may be the one
class NamedOne {
  String pickFirst({String? n}) => source();
  String pickSecond({String? n}) => 'constant';
  String pickNeither({String? n}) => 'constant';
}

class NamedTwo {
  String pickFirst({String? n, String? m}) => 'constant';
  String pickSecond({String? n, String? m}) => source();
  String pickNeither({String? n, String? m}) => 'constant';
}

void retNamedFirstF(dynamic d) {
  sink(d.pickFirst(n: 'k') as String);
}

void retNamedSecondF(dynamic d) {
  sink(d.pickSecond(n: 'k') as String);
}

void retNamedNeitherC(dynamic d) {
  sink(d.pickNeither(n: 'k') as String);
}

class Later {
  Future<String> pickLater() async => source();
}

Future<void> retAwaitF(dynamic d) async {
  sink(await d.pickLater() as String);
}

class InTry {
  String pickInTry() => source();
  String raise() => throw source();
}

void retInTryF(dynamic d) {
  try {
    sink(d.pickInTry() as String);
  } catch (e) {}
}

// what a candidate throws is still caught
void thrownInTryF(dynamic d) {
  try {
    d.raise();
  } catch (e) {
    sink(e as String);
  }
}

class Discarded {
  void feed(String s) {
    sink(s);
  }
}

// the result is not used: the call of the candidate still runs
void discardedF(dynamic d) {
  d.feed(source());
}
