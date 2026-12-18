// A list of records whose field `a` is tainted and whose field `b` is not. Read through a copy that a function made (a spread, `add`),
// `b` is tainted too: the summary of the function does not keep the shape of what it copied (OutElem.KeepShape). A function whose name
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

class Fin {
  final String a;
  final String b;
  Fin(this.a, this.b);
}

List<Fin> copyFin(List<Fin> es) => [...es];

// final fields, and the list built in the argument
void copyFinalF() {
  final es = copyFin([Fin(source(), 'x')]);
  sink(es[0].a);
}

void copyFinalIndexFpC() {
  final es = copyFin([Fin(source(), 'x')]);
  sink(es[0].b);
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

void copyListIndexFpC() {
  final es = [Entry(source(), 'x')];
  final c = copyList(es);
  sink(c[0].b);
}

void copyListForFpC() {
  final es = [Entry(source(), 'x')];
  for (final e in copyList(es)) {
    sink(e.b);
  }
}

void addForFpC() {
  final l = <Entry>[];
  add(l, Entry(source(), 'x'));
  for (final e in l) {
    sink(e.b);
  }
}
