// Branches on a field that only holds constants of the program: the side that no store can take reaches no sink. Each way a
// field may be written where no store is seen is a pair with a finding that stays. The cases are named after the function
// that has the source; the name ends in F (a finding) or C (none). A program in bin/, which no other package can import, so that
// nothing outside it writes a field. (cmd/rivus/dart_fieldbranch_test.go)
import 'package:fieldbranch/lib.dart';

class Off {
  final bool v;
  Off({this.v = false});
}

void offRun(Off o, String s) {
  if (o.v) sink(s);
}

// a parameter left out takes its default
void omittedC() => offRun(Off(), source());

void writtenFalseC() => offRun(Off(v: false), source());

class On {
  final bool v;
  On({this.v = false});
}

void onRun(On o, String s) {
  if (o.v) sink(s);
}

void writtenTrueF() => onRun(On(v: true), source());

class Dflt {
  final bool v;
  Dflt({this.v = true});
}

void dfltRun(Dflt o, String s) {
  if (o.v) sink(s);
}

void defaultTrueF() => dfltRun(Dflt(), source());

class Quiet {
  bool w = false;
}

void quietRun(Quiet q, String s) {
  if (q.w) sink(s);
}

void initializedC() => quietRun(Quiet(), source());

class Set_ {
  bool w = false;
}

void setRun(Set_ q, String s) {
  if (q.w) sink(s);
}

void assignedF() {
  final q = Set_();
  q.w = true;
  setRun(q, source());
}

class Dyn {
  bool dynFlag = false;
}

void dynRun(Dyn q, String s) {
  if (q.dynFlag) sink(s);
}

void dynamicF() {
  final q = Dyn();
  final dynamic d = q;
  d.dynFlag = true;
  dynRun(q, source());
}

class Decoded {
  final bool v;
  Decoded(this.v);
  Decoded.fromJson(Map<String, dynamic> j) : v = j['v'] as bool;
}

void decodedRun(Decoded o, String s) {
  if (o.v) sink(s);
}

void jsonF() {
  decodedRun(Decoded(false), 'x');
  decodedRun(Decoded.fromJson({}), source());
}

class Filled {
  bool f = false;
}

external void fill(Filled o);

void filledRun(Filled o, String s) {
  if (o.f) sink(s);
}

void unreadF() {
  final o = Filled();
  fill(o);
  filledRun(o, source());
}

class Handed {
  bool h = false;
}

external dynamic get opaque;

void handedRun(Handed o, String s) {
  if (o.h) sink(s);
}

// given to a method of a dynamic value that no class of the program has
void handedF() {
  final o = Handed();
  opaque.fillIn(o);
  handedRun(o, source());
}

class Base {}

class Child extends Base {
  bool e = false;
}

external void fillBase(Base o);

void childRun(Child o, String s) {
  if (o.e) sink(s);
}

void giveBase(Base b) {
  fillBase(b);
}

// given to the unread function under the type of its superclass
void childF() {
  final Child o = Child();
  giveBase(o);
  childRun(o, source());
}

class Kept {
  bool open = false;
}

void keptRun(Kept k, String s) {
  if (k.open) sink(s);
}

// the object is made before: that the field is public says nothing in a program
void keptC(Kept k) => keptRun(k, source());

void main() {
  keptC(Kept());
  omittedC();
  writtenFalseC();
  writtenTrueF();
  defaultTrueF();
  initializedC();
  assignedF();
  dynamicF();
  jsonF();
  unreadF();
  childF();
  handedF();
}
