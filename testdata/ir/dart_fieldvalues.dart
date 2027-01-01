abstract class Out { void e(String s); }
class A implements Out { @override void e(String s) {} }
class B implements Out { @override void e(String s) {} }
class X {
  Out out;
  Out _o = A();
  Out? spare;
  X(this.out);
  X.none() : out = A();
  X.opt([this.out = const C()]);
  X.req({this.out = const C()});
  void add(String v) { out.e(v); }
  void open(Out o) { out = o; }
  set other(Out o) { out = o; }
}
class Y extends X { Y() : super(A()); void change() { out = B(); } }
class H { X? x; }
X? g;
X mk(Out o) => X(o);
X fac() => X(A());

void literal() {
  final a = X(A()); // ask out: A
  final b = X(B()); // ask out: B
  a.add('a'); b.add('b');
}
void factories() {
  final a = mk(A()); // ask out: A
  final b = fac(); // ask out: A
  a.add('a'); b.add('b');
}
void named() {
  final a = X.none(); // ask out: A
  a.add('a');
}
void setter() {
  final a = X(A()); // ask out: A B
  a.open(B());
}
void declaredSetter() {
  final a = X(A()); // ask out: A B
  a.other = B();
}
void twice() {
  final a = X(A()); // ask out: A B
  a.out = B();
}
void cascade() {
  final a = X(A())..out = B(); // ask out: A B
  a.add('a');
}
void swap(X x) { x.out = B(); }
void callee() {
  final a = X(A()); // ask out: A B
  swap(a);
}
void dump(void Function(String) f) { f('v'); }
void tearoff() {
  final a = X(A()); // ask out: A
  dump(a.out.e);
}
// the tear-off passes on what its caller gives it, which is not followed
void boundSet() {
  final a = X(A()); // ask out: untraced the type of a stored value
  final f = a.open;
  f(B());
}
void load(X x) { x.add('a'); }
void loaded() {
  final a = X(A()); // ask out: A
  load(a);
}
void closure() {
  final a = X(A()); // ask out: A B
  final f = () { a.out = B(); };
  f();
}
void reassigned() {
  var a = X(A()); // ask out: untraced
  final f = () { a.out = B(); };
  a = X(A()); // ask out: untraced
  f();
}
void global() {
  final a = X(A()); // ask out: untraced
  g = a;
  g!.out = B();
}
void holder() {
  final a = X(A()); // ask out: untraced
  final h = H();
  h.x = a;
  h.x!.out = B();
}
void list() {
  final a = X(A()); // ask out: untraced
  final l = [a];
  l[0].out = B();
}
void dyn() {
  final a = X(A()); // ask out: A B
  dynamic d = a;
  d.out = B();
}
void dynCall() {
  final a = X(A()); // ask out: untraced
  dynamic d = a;
  d.open(B());
}
void subclass() {
  final a = Y();
  a.change();
  ask(a); // ask out: A B
}
void sdk() {
  final a = X(A()); // ask out: untraced
  print(a);
}
X handOut() {
  final a = X(A()); // ask out: untraced
  return a;
}
void pick(bool c) {
  final a = X(A());
  final b = X(B());
  ask(c ? a : b); // ask out: untraced
}
void ask(X x) {}

// an argument that a call leaves out is nil in the IR, and the parameter holds its default
class C implements Out { const C(); @override void e(String s) {} }
void optional() {
  final a = X.opt(); // ask out: untraced
  final b = X.req(); // ask out: untraced
}
class X2 extends X {
  X2() : super(A());
  @override
  String toString() { out = B(); return ''; }
}
// an interpolation of a value typed Object runs toString with no call in the IR
void interpolated() {
  Object o = X2();
  final s = '$o';
  ask(o as X); // ask out: untraced
}
void compared() {
  final a = X(A()); // ask out: A
  if (a != null) { a.add('a'); }
}
void nulled() {
  final a = X(A()); // ask spare:
  a.spare = null;
}
void equalsValue() {
  Object o = X(A()); // ask out: untraced
  if (o == 'x') { print('x'); }
}

// code of the object that runs with no call in the IR
class X4 extends X {
  X4() : super(A());
  @override
  int get hashCode { out = B(); return 0; }
  set poke(int v) { out = B(); }
  int get peek { out = B(); return 0; }
}
void dynamicSetter() {
  final a = X4();
  dynamic d = a;
  d.poke = 1;
  ask(a); // ask out: untraced
}
void dynamicGetter() {
  final a = X4();
  dynamic d = a;
  d.peek;
  ask(a); // ask out: untraced
}
void sdkGetter() {
  final a = X4();
  Object o = a;
  o.hashCode;
  ask(a); // ask out: untraced
}

void main() {
  literal(); factories(); named(); setter(); declaredSetter(); twice(); cascade(); callee(); tearoff(); boundSet(); optional(); interpolated(); compared(); equalsValue(); nulled(); dynamicSetter(); dynamicGetter(); sdkGetter();
  loaded(); closure(); reassigned(); global(); holder(); list(); dyn(); dynCall(); subclass(); sdk(); handOut(); pick(true);
}
