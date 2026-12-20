import 'lib.dart';
import '.generated/gen_hidden.dart';

// Repro code of cases found by reading the extractor's output.

// --- a case that is not empty does not fall into the next one (Dart 3) -

void switchNoFallthrough(int k) {
  var q = 'safe';
  switch (k) {
    case 1:
      q = source(); // @source(switch-no-fallthrough)
    case 2:
      q = 'fixed';
  }
  sink(q); // @sink(switch-no-fallthrough)
}

// --- a super parameter reaches the field of the base class ------------

class BaseP {
  BaseP(this.v);
  final String v;
}

class DerivedP extends BaseP {
  DerivedP(super.v);
}

void superParameter() {
  final s = source(); // @source(super-param)
  sink(DerivedP(s).v); // @sink(super-param)
}

// --- the initializer of a field of a class that has no constructor ----

class Holder {
  final String v = source(); // @source(holder-field)
}

void holderField() {
  sink(Holder().v); // @sink(holder-field)
}

// --- ??= assigns only when the variable is null -----------------------

void nullAwareAssign() {
  String? s = source(); // @source(null-aware-assign)
  s ??= 'default';
  sink(s); // @sink(null-aware-assign)
}

// --- a call in a cascade that has no target is a call of this ---------

class Page {
  Page(this.title);
  final String title;
  String _header() => '<h1>$title</h1>';
  String render() => (StringBuffer()..write(_header())).toString();
}

void cascadeImplicitThis() {
  final s = source(); // @source(cascade-implicit-this)
  sink(Page(s).render()); // @sink(cascade-implicit-this)
}

// --- the initializer list reads a this.x parameter --------------------

class Req {
  Req(this.raw) : path = raw.trim();
  final String raw;
  final String path;
}

void initializerListReadsParameter() {
  final s = source(); // @source(initializer-list-param)
  sink(Req(s).path); // @sink(initializer-list-param)
}

// --- an operator that is used with an assignment ----------------------

class Acc {
  Acc(this.s);
  String s;
  Acc operator +(String o) => Acc(s + o);
}

void compoundOperator() {
  var a = Acc('x');
  final t = source(); // @source(compound-operator)
  a += t;
  sink(a.s); // @sink(compound-operator)
}

void plainOperator() {
  final t = source(); // @source(plain-operator)
  final b = Acc('x') + t;
  sink(b.s); // @sink(plain-operator)
}

// --- the implicit super() runs the field initializers of the base class

class BaseImp {
  final String v = source(); // @source(implicit-super-field)
  final String w = source(); // @source(implicit-super-no-ctor)
}

class DerivedImp extends BaseImp {
  DerivedImp(this.x);
  final int x;
}

class DerivedNoCtor extends BaseImp {}

void implicitSuper() {
  sink(DerivedImp(1).v); // @sink(implicit-super-field)
  sink(DerivedNoCtor().w); // @sink(implicit-super-no-ctor)
}

class BaseBody {
  BaseBody() {
    v = source(); // @source(implicit-super-body)
  }
  late String v;
}

class DerivedBody extends BaseBody {
  DerivedBody(this.n);
  final int n;
}

void implicitSuperBody() {
  sink(DerivedBody(2).v); // @sink(implicit-super-body)
}

// --- a super parameter together with an explicit super.named() -

class BaseNamed {
  BaseNamed.named(this.v);
  final String v;
}

class DerivedNamed extends BaseNamed {
  DerivedNamed(super.v) : super.named();
}

void superParamWithNamed() {
  final s = source(); // @source(super-param-named)
  sink(DerivedNamed(s).v); // @sink(super-param-named)
}

// --- the field initializers of a mixin run in the constructor of the class that uses it

mixin Tagged {
  final String tag = source(); // @source(mixin-field)
}

class Doc with Tagged {
  Doc(this.id);
  final int id;
}

class DocNoCtor with Tagged {}

void mixinField() {
  sink(Doc(1).tag); // @sink(mixin-field)
}

mixin Tagged2 {
  final String tag2 = source(); // @source(mixin-field-no-ctor)
}

class DocNoCtor2 with Tagged2 {}

void mixinFieldNoCtor() {
  sink(DocNoCtor2().tag2); // @sink(mixin-field-no-ctor)
}

// --- an enum field with an initializer ---------------------------

enum Level {
  low(1),
  high(2);

  const Level(this.n);
  final int n;
  final String label = 'level';
}

String levelLabel() => Level.low.label;

// --- an assert in the initializer list of a constructor runs like one in a body

bool _auditInit(String p) {
  sink(p); // @sink(assert-initializer)
  return true;
}

class AssertInit {
  final String s;
  AssertInit(String p) : assert(true, 'bad ${_auditInit(p)}'), s = p;
}

void assertInitializer() {
  AssertInit(source()); // @source(assert-initializer)
}

// --- a file in a hidden directory that the code imports is read as a dependency

void hiddenDirectory() {
  final v = source(); // @source(hidden-dir)
  sink(hiddenPass(v)); // @sink(hidden-dir)
}

void hiddenDirectoryConstant() {
  sink(hiddenConstant(source())); // @sink(none)
}
