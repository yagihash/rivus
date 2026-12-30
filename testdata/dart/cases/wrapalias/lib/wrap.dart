// A callee wraps what it is given in an object of its own and keeps that in a list or a field of another object: a write
// through the wrapper is a write to what was given. A function whose name ends in F has a flow; one that ends in C has none.
import 'lib.dart';

abstract class Sub {
  void handle(String s);
}

class Seen implements Sub {
  String val = '';
  void handle(String s) {
    val = s;
  }
}

class Entry {
  final Sub sub;
  Entry(this.sub);
}

class Bus {
  final List<Entry> subs = [];
  void subscribe(Sub s) {
    subs.add(Entry(s));
  }

  void dispatch(String v) {
    for (final e in subs) {
      e.sub.handle(v);
    }
  }
}

void listAddF() {
  final b = Bus();
  final seen = Seen();
  b.subscribe(seen);
  b.dispatch(source());
  sink(seen.val);
}

// another object than the one that was subscribed
void listAddOtherC() {
  final b = Bus();
  final seen = Seen();
  final other = Seen();
  b.subscribe(seen);
  b.dispatch(source());
  sink(other.val);
}

// a constant is handed out
void listAddConstC() {
  final b = Bus();
  final seen = Seen();
  b.subscribe(seen);
  b.dispatch('x');
  sink(seen.val);
}

class Slot {
  final List<Entry?> subs = [null];
  void subscribe(Sub s) {
    subs[0] = Entry(s);
  }
}

void indexSetF() {
  final b = Slot();
  final seen = Seen();
  b.subscribe(seen);
  b.subs[0]!.sub.handle(source());
  sink(seen.val);
}

class Bare {
  final List<Sub> subs = [];
  void subscribe(Sub s) {
    subs.add(s);
  }
}

void unwrappedF() {
  final b = Bare();
  final seen = Seen();
  b.subscribe(seen);
  b.subs[0].handle(source());
  sink(seen.val);
}

class Twice {
  final List<Entry> subs = [];
  void put(Sub s) {
    subs.add(Entry(s));
  }

  void subscribe(Sub s) {
    put(s);
  }
}

void twoCallsF() {
  final b = Twice();
  final seen = Seen();
  b.subscribe(seen);
  b.subs[0].sub.handle(source());
  sink(seen.val);
}

class Box {
  Entry? e;
  void set(Sub s) {
    e = Entry(s);
  }
}

void fieldF() {
  final b = Box();
  final seen = Seen();
  b.set(seen);
  b.e!.sub.handle(source());
  sink(seen.val);
}

void fieldOtherBoxC() {
  final b = Box();
  final c = Box();
  final seen = Seen();
  final other = Seen();
  b.set(seen);
  c.set(other);
  c.e!.sub.handle(source());
  sink(seen.val);
}

void put(List<Entry> l, Sub s) {
  l.add(Entry(s));
}

void listParamF() {
  final l = <Entry>[];
  final seen = Seen();
  put(l, seen);
  l[0].sub.handle(source());
  sink(seen.val);
}

class Wrap {
  final Entry e;
  Wrap(this.e);
}

Wrap wrapped(Sub s) => Wrap(Entry(s));

void resultF() {
  final seen = Seen();
  final w = wrapped(seen);
  w.e.sub.handle(source());
  sink(seen.val);
}

void resultOtherC() {
  final seen = Seen();
  final other = Seen();
  final w = wrapped(other);
  w.e.sub.handle(source());
  sink(seen.val);
}

class Deep {
  final List<Wrap> l = [];
  void set(Sub s) {
    l.add(Wrap(Entry(s)));
  }
}

void deepF() {
  final b = Deep();
  final seen = Seen();
  b.set(seen);
  b.l[0].e.sub.handle(source());
  sink(seen.val);
}
