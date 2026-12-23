// An object put into a field that is declared of a type parameter, and a field of that object read back. A function whose name
// ends in N has the finding, one that ends in C has no finding (another field is read, or a clean value is put in).
// (cmd/rivus/dart_typeparamfield_test.go)
import 'package:gen/gen.dart';

import 'lib.dart';

class St {
  St(this.a, this.b);
  final String a, b;
}

class Pg<T> {
  Pg(this.n);
  final T n;
}

Pg<T> pw<T>(T s) => Pg<T>(s);

void ctorN() {
  sink(Pg<St>(St(source(), '')).n.a);
}

void ctorOtherC() {
  sink(Pg<St>(St(source(), '')).n.b);
}

void wrapperN() {
  sink(pw(St(source(), '')).n.a);
}

class PgObject<T extends Object> {
  PgObject(this.n);
  final T n;
}

void boundObjectN() {
  sink(PgObject<St>(St(source(), '')).n.a);
}

class PgSt<T extends St> {
  PgSt(this.n);
  final T n;
}

void boundClassN() {
  sink(PgSt<St>(St(source(), '')).n.a);
}

class PgNull<T> {
  PgNull(this.n);
  T? n;
}

void nullableN() {
  sink(PgNull<St>(St(source(), '')).n!.a);
}

class Sub extends Pg<St> {
  Sub(super.n);
}

void subclassN() {
  sink(Sub(St(source(), '')).n.a);
}

class Nest<T> {
  Nest(T n) : inner = Pg<T>(n);
  final Pg<T> inner;
}

void nestedN() {
  sink(Nest<St>(St(source(), '')).inner.n.a);
}

void closureN() {
  final p = Pg<St>(St(source(), ''));
  String read() => p.n.a;
  sink(read());
}

extension type Wrapped<T>(T n) {}

void extensionTypeN() {
  sink(Wrapped<St>(St(source(), '')).n.a);
}

void extensionTypeOtherC() {
  sink(Wrapped<St>(St(source(), '')).n.b);
}

// a package that is not the project's holds the object

void dependencyN() {
  sink(Gc<St>(St(source(), '')).n.a);
}

void dependencyWrapN() {
  sink(wrap(St(source(), '')).n.a);
}

void dependencyOtherC() {
  sink(wrap(St(source(), '')).n.b);
}

class OnGc extends Gb<St> {
  @override
  void onC(Gc<St> c) => dependencyCallbackRead(c);
}

void dependencyCallbackRead(Gc<St> c) {
  sink(c.n.a);
}

void dependencyCallbackStart() {
  OnGc().put(St(source(), ''));
}

// shapes that are found without the type parameter being involved in the read, and have to stay so

class AsObject {
  AsObject(this.n);
  final Object n;
}

void objectFieldN() {
  sink((AsObject(St(source(), '')).n as St).a);
}

class Concrete {
  Concrete(this.n);
  final St n;
}

void concreteFieldN() {
  sink(Concrete(St(source(), '')).n.a);
}

class Getter<T> {
  Getter(this.n);
  final T n;
  T get() => n;
}

void getterN() {
  sink(Getter<St>(St(source(), '')).get().a);
}

class Later<T> {
  T? n;
  T get() => n!;
}

void assignedN() {
  final g = Later<St>();
  g.n = St(source(), '');
  sink(g.n!.a);
}

// the object is stored from outside and read by the class as a type parameter
void assignedThenReadInsideN() {
  final g = Later<St>();
  g.n = St(source(), '');
  sink(g.get().a);
}

class Mut {
  String a = '';
  String b = '';
}

void writtenIntoN() {
  final g = Pg<Mut>(Mut());
  g.n.a = source();
  sink(g.n.a);
}

void stringN() {
  sink(Pg<String>(source()).n);
}

void listArgumentN() {
  sink(Pg<List<String>>([source()]).n.first);
}

class Listed<T> {
  Listed(this.n);
  final List<T> n;
}

void listOfParameterN() {
  sink(Listed<St>([St(source(), '')]).n.first.a);
}

void cleanStringC() {
  Pg<String>(source());
  sink(Pg<String>('clean').n);
}

void cleanIntC() {
  Pg<St>(St(source(), ''));
  sink(Pg<int>(1).n);
}
