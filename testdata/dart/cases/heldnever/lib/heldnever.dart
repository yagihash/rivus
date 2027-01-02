// The source and the sink of a call through a field are below one function, so the flow is a finding of that function,
// which no caller judges. A scenario is a function with a source of its own, and what calls it. One whose name ends in
// C can only run A. One that ends in F may run B too, or has a caller that is not all seen, and must keep the flow to B.
// This library has no main; the program that uses it (bin/app.dart) has one.
import 'lib.dart';

abstract class Out {
  void put(String s);
}

class A implements Out {
  @override
  void put(String s) {
    sink(s);
  }
}

class B implements Out {
  @override
  void put(String s) {
    sink(s);
  }
}

class X {
  Out out;
  X(this.out);
}

class Fn {
  void Function(String) fn;
  Fn(this.fn);
}

void sinkOfA(String s) {
  A().put(s);
}

void sinkOfB(String s) {
  B().put(s);
}

// holds B, so that B is a candidate of every call
void _others() {
  X(B()).out.put('k');
  Fn(sinkOfB).fn('k');
}

void run() {
  _others();
  _runLiteral();
  _runConstructor();
  _runTwoCalls();
  _runClimb();
  _runFuncField();
  _runMethodValue();
  _runGiven();
  _runOneOfTwo();
  _runReplaced();
  _runRecursionSwap();
  _runRecursion();
  _runRecursionNew();
  _runLibrary();
  _runFuncValue((f) => f(X(B())));
  _runDynamic(X(B()));
  _runRedirected();
  _runMethod(Loader());
  _runClosureCapture()();
  _runForward();
  _runCascade();
  _runConditionalMethodValue(true);
  _runBothWays();
  _positionalF(X(A()));
  _byPositional();
  _namedF(X(A()));
  _byNamed();
  _fieldF(X(A()));
  const Service().go();
  _listedF(X(A()));
  _byList();
}

// --- decided: every call passes an object that holds A

void _literalC(X x) {
  x.out.put(source());
}

void _runLiteral() {
  _literalC(X(A()));
}

X newX(Out o) => X(o);

void _constructorC(X x) {
  x.out.put(source());
}

void _runConstructor() {
  _constructorC(newX(A()));
}

void _twoCallsC(X x) {
  x.out.put(source());
}

void _runTwoCalls() {
  _twoCallsC(X(A()));
  _twoCallsC(newX(A()));
}

void _climbC(X x) {
  x.out.put(source());
}

void _climbMid(X x) {
  _climbC(x);
  _climbC(x);
}

void _runClimb() {
  _climbMid(X(A()));
}

void _funcFieldC(Fn x) {
  x.fn(source());
}

void _runFuncField() {
  _funcFieldC(Fn(sinkOfA));
}

void _methodValueC(X x) {
  _emit(x.out.put);
}

void _emit(void Function(String) w) {
  w(source());
}

void _runMethodValue() {
  _methodValueC(X(A()));
}

void _givenC(void Function(String) w) {
  w(source());
}

void _runGiven() {
  final a = X(A());
  _givenC(a.out.put);
}

// --- kept: one call passes B

void _oneOfTwoF(X x) {
  x.out.put(source());
}

void _runOneOfTwo() {
  _oneOfTwoF(X(A()));
  _oneOfTwoF(X(B()));
}

void _replacedF(X x) {
  x.out.put(source());
}

void _runReplaced() {
  final a = X(A());
  a.out = B();
  _replacedF(a);
}

void _recursionSwapF(X x, X y, int n) {
  x.out.put(source());
  if (n > 0) {
    _recursionSwapF(y, x, n - 1);
  }
}

void _runRecursionSwap() {
  _recursionSwapF(X(A()), X(B()), 1);
}

// (the walk of the object's uses stops in a recursion that passes the object on: nothing is decided)
void _recursionF(X x, int n) {
  x.out.put(source());
  if (n > 0) {
    _recursionF(x, n - 1);
  }
}

void _runRecursion() {
  _recursionF(X(A()), 2);
}

void _recursionNewF(X x, int n) {
  x.out.put(source());
  if (n > 0) {
    _recursionNewF(X(B()), n - 1);
  }
}

void _runRecursionNew() {
  _recursionNewF(X(A()), 1);
}

// --- kept: not every call is seen

// called by the user of the library too
void libraryF(X x) {
  x.out.put(source());
}

void _runLibrary() {
  libraryF(X(A()));
}

void _funcValueF(X x) {
  x.out.put(source());
}

void _runFuncValue(void Function(void Function(X)) each) {
  _funcValueF(X(A()));
  each(_funcValueF);
}

void _dynamicF(X x) {
  x.out.put(source());
}

void _runDynamic(dynamic other) {
  _dynamicF(X(A()));
  _dynamicF(other);
}

class Redirected {
  Redirected.redirectedF(X x) {
    x.out.put(source());
  }

  factory Redirected(X x) = Redirected.redirectedF;
}

class RedirectedUse {
  static void use() {
    Redirected.redirectedF(X(A()));
    Redirected(X(B()));
  }
}

void _runRedirected() {
  RedirectedUse.use();
}

abstract class Loads {
  void methodF(X x);
}

// a method is not decided: it may be called through an interface (here even a call with an object that holds A only)
class Loader implements Loads {
  @override
  void methodF(X x) {
    x.out.put(source());
  }
}

void _runMethod(Loads l) {
  l.methodF(X(A()));
}

void _deadRecursionF(X x, int n) {
  x.out.put(source());
  if (n > 0) {
    _deadRecursionF(x, n - 1);
  }
}

void _closureCaptureF(X x) {
  x.out.put(source());
}

void Function() _runClosureCapture() {
  final a = X(A());
  void f() {
    _closureCaptureF(a);
  }

  a.out = B();
  return f;
}

void _forwardedF(X x) {
  x.out.put(source());
}

// hands on what the user of the library gives
void forward(X x) {
  _forwardedF(x);
}

void _runForward() {
  forward(X(A()));
}

void _cascadeF(X x) {
  x.out.put(source());
}

void _runCascade() {
  final a = X(A())..out = B();
  _cascadeF(a);
}

void _conditionalMethodValueF(void Function(String) w) {
  w(source());
}

void _runConditionalMethodValue(bool c) {
  final a = X(A()), b = X(B());
  _conditionalMethodValueF(c ? a.out.put : b.out.put);
}

// --- kept: a default value names the function, which whoever reads the parameter calls

void _positionalF(X x) {
  x.out.put(source());
}

void _byPositional([void Function(X) f = _positionalF]) {
  f(X(B()));
}

void _namedF(X x) {
  x.out.put(source());
}

void _byNamed({void Function(X) f = _namedF}) {
  f(X(B()));
}

void _fieldF(X x) {
  x.out.put(source());
}

class Service {
  final void Function(X) load;
  const Service({this.load = _fieldF});
  void go() {
    load(X(B()));
  }
}

void _listedF(X x) {
  x.out.put(source());
}

void _byList([List<void Function(X)> fs = const [_listedF]]) {
  for (final f in fs) {
    f(X(B()));
  }
}

// --- two ways to one place: the one through the field, and one that does not go through it

void _bothWaysF(X x) {
  final v = source();
  x.out.put(v);
  B().put(v);
}

void _runBothWays() {
  _bothWaysF(X(A()));
}
