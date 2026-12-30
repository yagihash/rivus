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

class Holder3 {
  Sub? s;
}

class Holder2 {
  Holder3 d = Holder3();
}

class Holder1 {
  Holder2 d = Holder2();
}

class Holder0 {
  Holder1 d = Holder1();
}

// more wrapped entries than a summary keeps
class Full {
  Entry? e0;
  Entry? e1;
  Entry? e2;
  Entry? e3;
  Entry? e4;
  Entry? e5;
  Entry? e6;
  Entry? e7;
  Entry? e8;
  Entry? e9;
  Entry? e10;
  Entry? e11;
  Entry? e12;
  Entry? e13;
  Entry? e14;
  Entry? e15;
  Entry? e16;
  Entry? e17;
  Entry? e18;
  Entry? e19;
  Entry? e20;
  Entry? e21;
  Entry? e22;
  Entry? e23;
  Entry? e24;
  Entry? e25;
  Entry? e26;
  Entry? e27;
  Entry? e28;
  Entry? e29;
  Entry? e30;
  Entry? e31;
  void set(Sub s) {
    e0 = Entry(s);
    e1 = Entry(s);
    e2 = Entry(s);
    e3 = Entry(s);
    e4 = Entry(s);
    e5 = Entry(s);
    e6 = Entry(s);
    e7 = Entry(s);
    e8 = Entry(s);
    e9 = Entry(s);
    e10 = Entry(s);
    e11 = Entry(s);
    e12 = Entry(s);
    e13 = Entry(s);
    e14 = Entry(s);
    e15 = Entry(s);
    e16 = Entry(s);
    e17 = Entry(s);
    e18 = Entry(s);
    e19 = Entry(s);
    e20 = Entry(s);
    e21 = Entry(s);
    e22 = Entry(s);
    e23 = Entry(s);
    e24 = Entry(s);
    e25 = Entry(s);
    e26 = Entry(s);
    e27 = Entry(s);
    e28 = Entry(s);
    e29 = Entry(s);
    e30 = Entry(s);
    e31 = Entry(s);
  }
}

void fillBoth(Full b, Holder0 h, Sub s) {
  b.set(s);
  h.d.d.d.s = s;
}

// the longer alias that the caller of a caller makes itself must not be pushed out by the wrapped ones
void pushedF() {
  final b = Full();
  final h = Holder0();
  final seen = Seen();
  fillBoth(b, h, seen);
  h.d.d.d.s!.handle(source());
  sink(seen.val);
}
