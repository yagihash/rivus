// Records whose field `a` is tainted and whose field `b` is not, which a function copies or puts into a list or a map. The fields
// stay apart, except where `addAll` (a model) copies them: the summary of such a function does not keep the shape of what it copied
// (OutElem.KeepShape). A function whose name
// ends in F has a flow that is found, C has none, FpC has no flow but is reported now (a known false positive: when it is fixed the
// test fails, and the name is to be changed to C). (cmd/rivus/dart_flatshape_test.go)
import 'lib.dart';

class Entry {
  String a;
  String b;
  Entry(this.a, this.b);
}

List<Entry> copyList(List<Entry> es) => [...es];

void add(List<Entry> l, Entry e) {
  l.add(e);
}

void addEach(List<Entry> l, List<Entry> es) {
  l.addAll(es);
}

// no function between the list and the read
void directC() {
  final es = [Entry(source(), 'x')];
  sink(es[0].b);
}

void copyListF() {
  final es = [Entry(source(), 'x')];
  final c = copyList(es);
  sink(c[0].a);
}

void copyListIndexC() {
  final es = [Entry(source(), 'x')];
  final c = copyList(es);
  sink(c[0].b);
}

void copyListForC() {
  final es = [Entry(source(), 'x')];
  for (final e in copyList(es)) {
    sink(e.b);
  }
}

void addForC() {
  final l = <Entry>[];
  add(l, Entry(source(), 'x'));
  for (final e in l) {
    sink(e.b);
  }
}

void addAllForFpC() {
  final l = <Entry>[];
  addEach(l, [Entry(source(), 'x')]);
  for (final e in l) {
    sink(e.b);
  }
}

// A function puts the record into a map: the fields stay apart, as they do where the caller writes the map itself.
void put(Map<int, Entry> m, Entry e) {
  m[0] = e;
}

void putMapC() {
  final m = <int, Entry>{};
  put(m, Entry(source(), 'x'));
  sink(m[0]!.b);
}

void putMapF() {
  final m = <int, Entry>{};
  put(m, Entry(source(), 'x'));
  sink(m[0]!.a);
}

void putList(List<Entry> l, Entry e) {
  l[0] = e;
}

void putListC() {
  final l = <Entry>[];
  putList(l, Entry(source(), 'x'));
  for (final e in l) {
    sink(e.b);
  }
}

void putListF() {
  final l = <Entry>[];
  putList(l, Entry(source(), 'x'));
  for (final e in l) {
    sink(e.a);
  }
}

// The same through a method and a map that a field holds, read by another method.
class StoreB {
  final m = <int, Entry>{};
  void put(Entry e) {
    m[0] = e;
  }

  void out() {
    for (final e in m.values) {
      storeC(e.b);
    }
  }
}

class StoreA {
  final m = <int, Entry>{};
  void put(Entry e) {
    m[0] = e;
  }

  void out() {
    for (final e in m.values) {
      storeF(e.a);
    }
  }
}

void storeC(String s) => sink(s);
void storeF(String s) => sink(s);

void runStoreB() {
  final s = StoreB();
  s.put(Entry(source(), 'x'));
  s.out();
}

void runStoreA() {
  final s = StoreA();
  s.put(Entry(source(), 'x'));
  s.out();
}

// The keys and the values of a map that a callee gives on whole stay apart.
Map<String, String> same(Map<String, String> m) => m;

void sameKeyC() {
  final m = same({'k': source()});
  for (final k in m.keys) {
    sink(k);
  }
}

void sameValueF() {
  final m = same({'k': source()});
  for (final v in m.values) {
    sink(v);
  }
}
