// Closures that are kept in a list or a field of an object, passed to a function that calls each of them in a loop on a
// record (a copy of it each time) and read at `.tag`: the summary of the callee has more elements than a summary keeps
// apart (widen), and what the closure captured must still be found. A function whose name ends in F has a flow; flowF and
// flowSingleF have one that is not found yet (the test does not ask for them).
import 'lib.dart' show source, sink;

class Rec {
  final String name;
  final String tag;
  Rec(this.name, this.tag);
  Rec copy({String? name, String? tag}) => Rec(name ?? this.name, tag ?? this.tag);
}

class Stage<T> {
  final String name;
  final T Function(T) fn;
  Stage(this.name, this.fn);
  T call(T v) {
    return fn(v);
  }

  Stage<T> then(Stage<T> b) {
    final first = this;
    T both(T v) {
      return b(first(v));
    }

    return Stage<T>('$name+${b.name}', both);
  }
}

class Pipe<T> {
  final List<Stage<T>> stages;
  Pipe(this.stages);
  T run(T v) {
    var cur = v;
    for (final s in stages) {
      cur = s(cur);
    }
    return cur;
  }
}

Stage<Rec> trimStage() {
  Rec trim(Rec r) => r.copy(name: r.name.trim());
  return Stage<Rec>('trim', trim);
}

Stage<Rec> markStage(String extra) {
  Rec mark(Rec r) => r.copy(tag: '${r.tag}/$extra');
  return Stage<Rec>('mark', mark);
}

Pipe<Rec> makeStages(String extra) {
  return Pipe<Rec>([trimStage().then(markStage(extra))]);
}

void flowF() {
  final stages = makeStages(source());
  final out = stages.run(Rec('a', 'b'));
  sink(out.tag);
}

void flowSingleF() {
  final p = Pipe<Rec>([markStage(source())]);
  sink(p.run(Rec('a', 'b')).tag);
}

void flowThenF() {
  final s = trimStage().then(markStage(source()));
  sink(s(Rec('a', 'b')).tag);
}

class Holder {
  final Stage<Rec> s;
  Holder(this.s);
  Rec run(Rec r) => s(r);
}

void holderF() {
  final h = Holder(markStage(source()));
  sink(h.run(Rec('a', 'b')).tag);
}

class HolderFn {
  final Rec Function(Rec) f;
  HolderFn(this.f);
  Rec run(Rec r) => f(r);
}

Rec Function(Rec) mk(String extra) {
  Rec mark(Rec r) => r.copy(tag: '${r.tag}/$extra');
  return mark;
}

void holderFnF() {
  final h = HolderFn(mk(source()));
  sink(h.run(Rec('a', 'b')).tag);
}

Rec runList(List<Stage<Rec>> l, Rec r) {
  var cur = r;
  for (final s in l) {
    cur = s(cur);
  }
  return cur;
}

void listParamF() {
  sink(runList([markStage(source())], Rec('a', 'b')).tag);
}

Rec runFns(List<Rec Function(Rec)> l, Rec r) {
  var cur = r;
  for (final f in l) {
    cur = f(cur);
  }
  return cur;
}

void listFnsF() {
  sink(runFns([mk(source())], Rec('a', 'b')).tag);
}

class FnList {
  final List<Rec Function(Rec)> fs;
  FnList(this.fs);
  Rec run(Rec r) {
    var cur = r;
    for (final f in fs) {
      cur = f(cur);
    }
    return cur;
  }
}

void fnListF() {
  sink(FnList([mk(source())]).run(Rec('a', 'b')).tag);
}

// a list of closures that captured the source is the key of a map (`putIfAbsent` writes its first argument to the cell of
// the keys): what the closures captured is written below the key, the elements of the list among the steps
Rec Function(Rec) mkKeyFn(String t) => (Rec r) => r.copy(tag: t);

void mapKeyFnsF() {
  final fns = <Rec Function(Rec)>[mkKeyFn(source())];
  final m = <List<Rec Function(Rec)>, int>{};
  m.putIfAbsent(fns, () => 1);
  var cur = Rec('a', 'b');
  for (final f in m.keys.first) {
    cur = f(cur);
  }
  sink(cur.tag);
}
