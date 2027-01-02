// A function value read from a field of an object, and a tear-off that binds the value of a field or of a parameter.
// Each scenario function passes a source to such a call: one whose name ends in C can only run A there; one that ends
// in F may run B too.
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

class Fx {
  void Function(String) f;
  Fx(this.f);
  void add(String s) {
    f(s);
  }
}

class X {
  Out out;
  X(this.out);
  void flush(String s) {
    dump(s, out.put);
  }

  void direct(String s) {
    final f = out.put;
    f(s);
  }
}

void dump(String s, void Function(String) w) {
  w(s);
}

void relay(String s, void Function(String) w) {
  dump(s, w);
}

void search(Fx x, String s) {
  x.add(s);
}

void flushTo(Out o, String s) {
  dump(s, o.put);
}

void other() {
  Fx(B().put).add('k');
  X(B()).flush('k');
  X(B()).direct('k');
  flushTo(B(), 'k');
}

void funcFieldC() {
  final a = Fx(A().put);
  a.add(source());
}

void funcFieldPassedOnC() {
  final a = Fx(A().put);
  search(a, source());
}

void funcFieldTwiceF() {
  final a = Fx(A().put);
  a.f = B().put;
  a.add(source());
}

void funcFieldByClosureF() {
  final a = Fx(A().put);
  final write = () {
    a.f = B().put;
  };
  write();
  a.add(source());
}

void methodValueC() {
  final a = X(A());
  a.flush(source());
}

void methodValueMadeC() {
  final a = X(A());
  dump(source(), a.out.put);
}

void methodValueDirectC() {
  final a = X(A());
  a.direct(source());
}

void methodValueRelayedC() {
  final a = X(A());
  relay(source(), a.out.put);
}

void methodValueParamC() {
  flushTo(A(), source());
}

void methodValueTwiceF() {
  final a = X(A());
  a.out = B();
  a.flush(source());
}

Out pick() => source() == '' ? A() : B();

void methodValueNotToldF() {
  flushTo(pick(), source());
}

// Two tear-offs of one method reach one call: each bound its own value.
void methodValueReassignedF() {
  final a = X(A());
  final b = X(B());
  var w = b.out.put;
  if (source() == '') {
    w = a.out.put;
  }
  w(source());
}

void methodValueOneOfF() {
  final a = X(A());
  final b = X(B());
  final w = source() == '' ? a.out.put : b.out.put;
  w(source());
}

void orPassed(void Function(String) w, Out x, String s) {
  if (source() == '') {
    w = x.put;
  }
  w(s);
}

void methodValuePassedOrF() {
  final b = X(B());
  orPassed(b.out.put, A(), source());
}

void Function(String)? kept;

void methodValueKeptF() {
  final a = X(A());
  final b = X(B());
  kept = b.out.put;
  var w = a.out.put;
  if (source() == '') {
    w = kept!;
  }
  w(source());
}

void main() {
  other();
  funcFieldC();
  funcFieldPassedOnC();
  funcFieldTwiceF();
  funcFieldByClosureF();
  methodValueC();
  methodValueMadeC();
  methodValueDirectC();
  methodValueRelayedC();
  methodValueParamC();
  methodValueTwiceF();
  methodValueNotToldF();
  methodValueReassignedF();
  methodValueOneOfF();
  methodValuePassedOrF();
  methodValueKeptF();
}
