// An object that is put into a list (a local one, or one that a top-level variable holds) by add(), and written through the list's
// element (`registry[0].v = source()`), is the same object as the one that was put in. A function whose name ends in F has a flow
// that is found, one that ends in C has none (cmd/rivus/dart_globalalias_test.go).

String source() => 'tainted';
void sink(String s) {}

class Obj {
  String v = '';
}

final List<Obj> registry = [];

// the object is in the literal of a local list: found
void localLiteralF() {
  final o = Obj();
  final reg = [o];
  reg[0].v = source();
  sink(o.v);
}

// put in by add() into a local list: found as well as the one in a literal
void localAddF() {
  final reg = <Obj>[];
  final o = Obj();
  reg.add(o);
  reg[0].v = source();
  sink(o.v);
}

// the list is a top-level variable: found
void globalAliasF() {
  final o = Obj();
  registry.add(o);
  registry[0].v = source();
  sink(o.v);
}

// another object than the one that was put in: no flow in truth
void globalAliasC() {
  final o = Obj();
  registry.add(Obj());
  registry[0].v = source();
  sink(o.v);
}

// the element that removeLast() hands out is the object that add() put in
void popF() {
  final o = Obj();
  final xs = <Obj>[];
  xs.add(o);
  xs.removeLast().v = source();
  sink(o.v);
}

// the element that removeLast() hands out is another object than the one that is read
void popC() {
  final o = Obj();
  final xs = <Obj>[];
  xs.add(Obj());
  xs.removeLast().v = source();
  sink(o.v);
}

// removeAt() hands out the element as well
void popAtF() {
  final o = Obj();
  final xs = <Obj>[];
  xs.add(o);
  xs.removeAt(0).v = source();
  sink(o.v);
}

// removeAt(1) of [a, b] hands out b, so a is not written
void popAtC() {
  final a = Obj();
  final b = Obj();
  final xs = <Obj>[a, b];
  xs.removeAt(1).v = source();
  sink(a.v);
}

// removeAt(1) of [a, b] hands out b
void popAtIdxF() {
  final a = Obj();
  final b = Obj();
  final xs = <Obj>[a, b];
  xs.removeAt(1).v = source();
  sink(b.v);
}
