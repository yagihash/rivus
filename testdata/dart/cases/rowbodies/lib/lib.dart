/// Functions of the project that rows of rules.yaml (bodies.replaced_by_rows) stand for. The name of each function that
/// reaches a sink says what becomes of it.
library;

String source() => 'x';
void sink(String s) {}

class Box {
  String v = '';
  // only puts the value in a field
  void set(String s) {
    v = s;
  }

  // a setter: a row writes its name without the `=`
  set value(String s) {
    v = s;
  }
}

// returns the value as it is
String ident(String s) => s;

// calls the function it is given
String each(String s, String Function(String) f) => f(s);

// has a sink of its own, with a source of its own
void inside() {
  sink(source());
}

// the same, and bodies.read_anyway keeps it
void keptBody() {
  sink(source());
}

// has a row that is only a place of a rule: the body stays
void marked(String s) {
  sink(source());
}

abstract class Runner {
  void run();
}

class Impl implements Runner {
  @override
  void run() {
    sink(source());
  }
}

T generic<T>(T v) {
  () {
    sink(source());
  }();
  return v;
}

void caller(Runner r) {
  sink(ident(source()));
  final b = Box()..set(source());
  sink(b.v);
  b.value = 'set';
  sink(each(source(), (x) {
    sink(x);
    return x;
  }));
  inside();
  keptBody();
  marked(source());
  r.run();
  generic(1);
  String closure(String s) {
    sink(source());
    return s;
  }

  sink(closure(source()));
}
