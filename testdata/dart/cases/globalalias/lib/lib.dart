// An object that is put into a list that a top-level variable holds, and written through the list's element
// (`registry[0].v = source()`), is the same object as the one that was put in. rivus does not follow this write: the
// finding is missed (a known miss; an object in the literal of a local list is found, one that add() put in is missed there too). A function whose name ends in F has a flow
// that is found, one that ends in C has none, one that ends in M has a flow that is missed today
// (cmd/rivus/dart_globalalias_test.go: fixing the miss is to change that test).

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

// put in by add() into a local list: missed as well, so the miss is of an object that add() put in, not only of a top-level list
void localAddM() {
  final reg = <Obj>[];
  final o = Obj();
  reg.add(o);
  reg[0].v = source();
  sink(o.v);
}

// the list is a top-level variable: missed
void globalAliasM() {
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
