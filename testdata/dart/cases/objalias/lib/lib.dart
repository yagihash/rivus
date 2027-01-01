// An object that is put into a field of another object, into a list, or captured by a bound method is the same object where it
// is written through the holder (internal/taint/aliassum.go, ptrcells.go). A function whose name ends in F has a flow; one that
// ends in C has none (a different object).

String source() => 'tainted';
void sink(String s) {}

class Stats {
  String last = '';
  final List<String> names = [];
}

class Noter {
  final Stats st;
  Noter(this.st);
  void call(String msg) {
    st.last = msg;
  }
}

typedef Handler = void Function(String);

class Route {
  final String name;
  final Handler h;
  Route(this.name, this.h);
}

extension Lookup on List<Route> {
  Route? find(String name) {
    for (final r in this) {
      if (r.name == name) {
        return r;
      }
    }
    return null;
  }
}

void callIt(Handler h, String m) {
  h(m);
}

void fanOut(List<Stats> all, String m) {
  for (final s in all) {
    s.names.add(m);
  }
}

void viaRoute(List<Route> table, String m) {
  final r = table.find('n');
  if (r != null) {
    r.h(m);
  }
}

// the constructor puts the object into a field, a method of the holder writes it
void ctorFieldF() {
  final st = Stats();
  final n = Noter(st);
  n.call(source());
  sink(st.last);
}

void ctorFieldC() {
  final st = Stats();
  final other = Stats();
  final n = Noter(other);
  n.call(source());
  sink(st.last);
}

// the object is an element of a list that a function walks
void listElemF() {
  final a = Stats();
  final all = [Stats(), a];
  fanOut(all, source());
  sink(a.names.first);
}

void listElemC() {
  final a = Stats();
  final all = [Stats()];
  fanOut(all, source());
  sink(a.names.isEmpty ? '' : a.names.first);
}

// a bound method carries its receiver, which is the object, not a copy
void boundMethodF() {
  final st = Stats();
  final note = Noter(st).call;
  callIt(note, source());
  sink(st.last);
}

void boundMethodC() {
  final st = Stats();
  final note = Noter(Stats()).call;
  callIt(note, source());
  sink(st.last);
}

// a closure held in a field of an object that a list holds, found by a lookup
void routeF() {
  final st = Stats();
  final table = [Route('n', Noter(st).call)];
  viaRoute(table, source());
  sink(st.last);
}

void routeC() {
  final st = Stats();
  final table = [Route('n', Noter(Stats()).call)];
  viaRoute(table, source());
  sink(st.last);
}

// an object that is read out of a list by an index (the pointees of the element cells, taint's elemPointees), and one that a function hands
// back (the aliasRet of its summary, retAliasLocs): a write through it is a write to the object, and a flow that goes this way says pointer_alias
void elemLoadF() {
  final a = Stats();
  final all = [a];
  all[0].last = source();
  sink(a.last);
}

void elemLoadC() {
  final a = Stats();
  final all = [Stats()];
  all[0].last = source();
  sink(a.last);
}

Stats same(Stats s) => s;

class Passer {
  Stats pass(Stats s) => s;
}

void retAliasF() {
  final a = Stats();
  same(a).last = source();
  sink(a.last);
}

// a method that hands back an argument, not `this`
void retPassF() {
  final a = Stats();
  Passer().pass(a).last = source();
  sink(a.last);
}

void retAliasC() {
  final a = Stats();
  same(Stats()).last = source();
  sink(a.last);
}

// A write through a closure that is cut at the depth limit still reaches the object that the closure captured: the loop below hands
// the event to a handler held in a route of a table of a server of a loop, and the caller reads what the handler
// wrote to the shared state (the cut drops the field `last`: the write is to the captured objects that have such a field, which the guard
// that holds only a limit does not).
class Guard {
  final Handler next;
  final int max;
  Guard(this.next, this.max);
  void call(String m) {
    if (m.length > max) {
      return;
    }
    next(m);
  }
}

class Server {
  final List<Route> table;
  final Stats st;
  Server(this.table, this.st);
  void serve(String m) {
    for (final r in table) {
      r.h(m);
    }
  }

  void close() {
    // a self-copy four steps deep: the callee keeps it (dartTrunc), the caller above cuts it
    st.count.count.count = st.count.count.count;
  }
}

class Loop {
  final Server srv;
  Loop(this.srv);
  void run(String m) {
    try {
      srv.serve(m);
    } finally {
      srv.close();
    }
  }
}

void deepClosureF() {
  final st = Stats();
  final table = [Route('n', Guard(Noter(st).call, 100).call)];
  Loop(Server(table, st)).run(source());
  sink(st.last);
}

void deepClosureC() {
  final st = Stats();
  final table = [Route('n', Guard(Noter(Stats()).call, 100).call)];
  Loop(Server(table, st)).run(source());
  sink(st.last);
}

// What the cut of deepClosure drops is the name of a field (capCutMirror narrows the captured objects by it). A closure that writes two
// fields of two captured objects is cut with two names, and both objects get the write (deepBothLastF, deepBothNameF); one that writes
// only `last` does not write to the `Tag` captured next to it, which has no such field (deepNarrowC). deepShallowF is the same
// closure called without the depth limit: the write is whole, and reaches both.
class Tag {
  String name = '';
}

class Both {
  final Stats st;
  final Tag tag;
  Both(this.st, this.tag);
  void call(String m) {
    st.last = m;
    tag.name = m;
  }
}

class NoterTag {
  final Stats st;
  final Tag tag;
  NoterTag(this.st, this.tag);
  void call(String m) {
    st.last = m;
  }
}

void deepBothLastF() {
  final st = Stats();
  final tag = Tag();
  final table = [Route('n', Guard(Both(st, tag).call, 100).call)];
  Loop(Server(table, st)).run(source());
  sink(st.last);
}

void deepBothNameF() {
  final st = Stats();
  final tag = Tag();
  final table = [Route('n', Guard(Both(st, tag).call, 100).call)];
  Loop(Server(table, st)).run(source());
  sink(tag.name);
}

void deepBothC() {
  final st = Stats();
  final tag = Tag();
  final table = [Route('n', Guard(Both(Stats(), Tag()).call, 100).call)];
  Loop(Server(table, st)).run(source());
  sink(tag.name);
}

void deepNarrowC() {
  final st = Stats();
  final tag = Tag();
  final table = [Route('n', Guard(NoterTag(st, tag).call, 100).call)];
  Loop(Server(table, st)).run(source());
  sink(tag.name);
}

// Two routes whose closures are cut below the step of the closure's captured values: the field that the cut dropped (`name`) is the
// one of Both's write, and Both's tag gets it (deepTwoRoutesNameF) while the tag of NoterTag, which has no such write, does not
// (deepTwoRoutesNarrowC).
void deepTwoRoutesNameF() {
  final st = Stats();
  final tag = Tag();
  final table = [Route('n', Guard(NoterTag(Stats(), Tag()).call, 100).call), Route('b', Guard(Both(st, tag).call, 100).call)];
  Loop(Server(table, st)).run(source());
  sink(tag.name);
}

void deepTwoRoutesNarrowC() {
  final st = Stats();
  final tag = Tag();
  final table = [Route('n', Guard(NoterTag(st, tag).call, 100).call), Route('b', Guard(Both(Stats(), Tag()).call, 100).call)];
  Loop(Server(table, st)).run(source());
  sink(tag.name);
}

void deepShallowF() {
  final st = Stats();
  final tag = Tag();
  Both(st, tag).call(source());
  sink(tag.name);
}

// The variable of a for-in over a list of an interface (the fan-out of the pipeline program of rivus-bench): which method it calls comes from the
// type of the variable (the element type of the list). Without the type the call has no callee, and the write that the method makes to the
// receiver (`last = m`, `names.add(m)`) is lost: the flow is missed with no word of it. C hands the message to other receivers.
abstract class Receiver {
  void take(String m);
}

class Drop implements Receiver {
  int n = 0;
  @override
  void take(String m) {
    n++;
  }
}

class Tally implements Receiver {
  final List<String> names = [];
  String last = '';
  @override
  void take(String m) {
    names.add(m);
    last = m;
  }
}

void fanout(List<Receiver> rxs, String m) {
  for (final rx in rxs) {
    rx.take(m);
  }
}

void forInTakeF() {
  final t = Tally();
  final rxs = <Receiver>[Drop(), t];
  fanout(rxs, source());
  sink(t.last);
}

void forInTakeNamesF() {
  final t = Tally();
  fanout([Drop(), t], source());
  sink(t.names.first);
}

void forInTakeC() {
  final t = Tally();
  fanout([Drop(), Tally()], source());
  sink(t.last);
}

// An element of a list that holds another object (`Rx` holds `Stats`): the callee writes through the element to the object it holds
// (`rx.st.names.add(m)`). The write reaches the object that was put into the element, not only the element. The variants change the depth,
// the number of fields, the way the result comes back (a return value).
class Rx {
  final Stats st;
  Rx(this.st);
}

class Rx2 {
  final Stats a;
  final Stats b;
  Rx2(this.a, this.b);
}

class Wrap {
  final Rx inner;
  Wrap(this.inner);
}

void fanPush(List<Rx> rxs, String m) {
  for (final rx in rxs) {
    rx.st.names.add(m);
  }
}

void fanSet(List<Rx> rxs, String m) {
  for (final rx in rxs) {
    rx.st.last = m;
  }
}

void fanPush2(List<Rx2> rxs, String m) {
  for (final rx in rxs) {
    rx.b.names.add(m);
  }
}

void fanDeep(List<Wrap> ws, String m) {
  for (final w in ws) {
    w.inner.st.last = m;
  }
}

void fanIdx(List<Rx> rxs, String m) {
  rxs[0].st.last = m;
}

List<Rx> fanRet(List<Rx> rxs, String m) {
  for (final rx in rxs) {
    rx.st.last = m;
  }
  return rxs;
}

void elemOfElemF() {
  final st = Stats();
  fanPush([Rx(st)], source());
  sink(st.names.first);
}

void elemOfElemC() {
  final st = Stats();
  fanPush([Rx(Stats())], source());
  sink(st.names.first);
}

void elemOfElemVarF() {
  final st = Stats();
  final rxs = [Rx(Stats()), Rx(st)];
  fanPush(rxs, source());
  sink(st.names.first);
}

void elemOfElemFieldF() {
  final st = Stats();
  fanSet([Rx(st)], source());
  sink(st.last);
}

void elemOfElemFieldC() {
  final st = Stats();
  fanSet([Rx(Stats())], source());
  sink(st.last);
}

void elemTwoFieldsF() {
  final a = Stats();
  final b = Stats();
  fanPush2([Rx2(a, b)], source());
  sink(b.names.first);
}

void elemTwoFieldsC() {
  final a = Stats();
  final b = Stats();
  fanPush2([Rx2(a, b)], source());
  sink(a.names.first);
}

void elemDeepF() {
  final st = Stats();
  fanDeep([Wrap(Rx(st))], source());
  sink(st.last);
}

void elemDeepC() {
  final st = Stats();
  fanDeep([Wrap(Rx(Stats()))], source());
  sink(st.last);
}

void elemIdxF() {
  final st = Stats();
  fanIdx([Rx(st)], source());
  sink(st.last);
}

void elemIdxC() {
  final st = Stats();
  fanIdx([Rx(Stats())], source());
  sink(st.last);
}

void elemRetF() {
  final st = Stats();
  final back = fanRet([Rx(st)], source());
  sink(back.first.st.last);
}

void elemRetC() {
  final st = Stats();
  final back = fanRet([Rx(Stats())], source());
  sink(st.last);
}

// The values of a map: an element of `m.values` is the object the map holds, so a write through it reaches the object that is read
// back by `m[k]` (the same for the `value` of an entry of `m.entries`). The loop over another map, and the key of an entry, write nowhere near it.
void mapValuesForInF() {
  final m = <String, Stats>{'a': Stats()};
  for (final v in m.values) {
    v.last = source();
  }
  sink(m['a']!.last);
}

void mapValuesForInC() {
  final m = <String, Stats>{'a': Stats()};
  final other = <String, Stats>{'a': Stats()};
  for (final v in other.values) {
    v.last = source();
  }
  sink(m['a']!.last);
}

void mapEntriesForInF() {
  final m = <String, Stats>{'a': Stats()};
  for (final e in m.entries) {
    e.value.last = source();
  }
  sink(m['a']!.last);
}

void mapEntriesForInC() {
  final m = <String, Stats>{'a': Stats()};
  final other = <String, Stats>{'a': Stats()};
  for (final e in other.entries) {
    e.value.last = source();
  }
  sink(m['a']!.last);
}

// the key of an entry is not the value
void mapEntriesKeyC() {
  final m = <String, Stats>{'a': Stats()};
  for (final e in m.entries) {
    sink(e.key);
  }
}

// The same through a copy of the values: `m.values.toList()`, `m.values` or `m.entries` kept in a variable, and a closure given to
// `m.entries.map` or `m.values.forEach`. The C of each writes into the objects of another map.
void mapValuesToListF() {
  final m = <String, Stats>{'a': Stats()};
  for (final v in m.values.toList()) {
    v.last = source();
  }
  sink(m['a']!.last);
}

void mapValuesToListC() {
  final m = <String, Stats>{'a': Stats()};
  final other = <String, Stats>{'a': Stats()};
  for (final v in other.values.toList()) {
    v.last = source();
  }
  sink(m['a']!.last);
}

void mapValuesVarF() {
  final m = <String, Stats>{'a': Stats()};
  final vs = m.values;
  for (final v in vs) {
    v.last = source();
  }
  sink(m['a']!.last);
}

void mapValuesVarC() {
  final m = <String, Stats>{'a': Stats()};
  final other = <String, Stats>{'a': Stats()};
  final vs = other.values;
  for (final v in vs) {
    v.last = source();
  }
  sink(m['a']!.last);
}

void mapEntriesVarF() {
  final m = <String, Stats>{'a': Stats()};
  final es = m.entries;
  for (final e in es) {
    e.value.last = source();
  }
  sink(m['a']!.last);
}

void mapEntriesVarC() {
  final m = <String, Stats>{'a': Stats()};
  final other = <String, Stats>{'a': Stats()};
  final es = other.entries;
  for (final e in es) {
    e.value.last = source();
  }
  sink(m['a']!.last);
}

void mapEntriesMapF() {
  final m = <String, Stats>{'a': Stats()};
  m.entries.map((e) {
    e.value.last = source();
    return 0;
  }).toList();
  sink(m['a']!.last);
}

void mapEntriesMapC() {
  final m = <String, Stats>{'a': Stats()};
  final other = <String, Stats>{'a': Stats()};
  other.entries.map((e) {
    e.value.last = source();
    return 0;
  }).toList();
  sink(m['a']!.last);
}

void mapValuesForEachF() {
  final m = <String, Stats>{'a': Stats()};
  m.values.forEach((v) {
    v.last = source();
  });
  sink(m['a']!.last);
}

void mapValuesForEachC() {
  final m = <String, Stats>{'a': Stats()};
  final other = <String, Stats>{'a': Stats()};
  other.values.forEach((v) {
    v.last = source();
  });
  sink(m['a']!.last);
}

void mapEntriesForEachF() {
  final m = <String, Stats>{'a': Stats()};
  m.entries.forEach((e) {
    e.value.last = source();
  });
  sink(m['a']!.last);
}

void mapValuesMapF() {
  final m = <String, Stats>{'a': Stats()};
  m.values.map((v) {
    v.last = source();
    return 0;
  }).toList();
  sink(m['a']!.last);
}

void writeAll(Iterable<Stats> xs) {
  for (final x in xs) {
    x.last = source();
  }
}

void mapValuesPassF() {
  final m = <String, Stats>{'a': Stats()};
  writeAll(m.values);
  sink(m['a']!.last);
}

void mapValuesPassToListF() {
  final m = <String, Stats>{'a': Stats()};
  writeAll(m.values.toList());
  sink(m['a']!.last);
}

void mapValuesPassC() {
  final m = <String, Stats>{'a': Stats()};
  final other = <String, Stats>{'a': Stats()};
  writeAll(other.values);
  sink(m['a']!.last);
}

List<Stats> allOf(Map<String, Stats> m) => m.values.toList();

void mapValuesRetF() {
  final m = <String, Stats>{'a': Stats()};
  for (final v in allOf(m)) {
    v.last = source();
  }
  sink(m['a']!.last);
}

void mapValuesRetC() {
  final m = <String, Stats>{'a': Stats()};
  final other = <String, Stats>{'a': Stats()};
  for (final v in allOf(other)) {
    v.last = source();
  }
  sink(m['a']!.last);
}

// The list that `m.values.toList()` makes is storage of its own: what is added to it, or stored into it, is not stored into the map,
// and a read of it does not read the keys of the map.
void mapValuesListAddC() {
  final m = <String, Stats>{'a': Stats()};
  final l = m.values.toList();
  l.add(Stats()..last = source());
  sink(m['a']!.last);
}

void mapValuesListAddWholeC() {
  final m = <String, String>{'a': 'x'};
  final l = m.values.toList();
  l.add(source());
  sink(m['a']!);
}

void mapValuesListSetC() {
  final m = <String, Stats>{'a': Stats()};
  final l = m.values.toList();
  final s = Stats();
  s.last = source();
  l[0] = s;
  sink(m['a']!.last);
}

void mapValuesListKeyC() {
  final m = <String, String>{source(): 'x'};
  sink(m.values.toList().first);
}
