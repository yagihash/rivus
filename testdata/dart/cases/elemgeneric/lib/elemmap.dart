// An element that a map or an iterator hands out keeps its fields: `Iterator.current`, and the `value` and `key` of a
// `MapEntry`, read the object behind the slot as an index does. A function whose name ends in F has a finding from its own
// source, one that ends in C (another field is read) has none. (cmd/rivus/dart_elemgeneric_test.go)
import 'lib.dart';

class P {
  String a, b;
  P(this.a, this.b);
}

Future<P> make(String s) async => P(s, 'x');

void current<T>(List<T> l, void Function(T) cb) {
  final i = l.iterator;
  while (i.moveNext()) {
    cb(i.current);
  }
}

void currentPF() {
  current<P>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void currentPC() {
  current<P>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void currentDynF() {
  current<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void currentDynC() {
  current<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void currentFutF() {
  current<Future<P>>([make(source())], (x) async {
    sink((await x).a);
  });
}

void currentFutC() {
  current<Future<P>>([make(source())], (x) async {
    sink((await x).b);
  });
}

void entry<T>(List<T> l, void Function(T) cb) {
  final m = <String, T>{'k': l[0]};
  for (final e in m.entries) {
    cb(e.value);
  }
}

void entryPF() {
  entry<P>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void entryPC() {
  entry<P>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void entryDynF() {
  entry<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void entryDynC() {
  entry<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void entryFutF() {
  entry<Future<P>>([make(source())], (x) async {
    sink((await x).a);
  });
}

void entryFutC() {
  entry<Future<P>>([make(source())], (x) async {
    sink((await x).b);
  });
}

void entryEach<T>(List<T> l, void Function(T) cb) {
  final m = <String, T>{'k': l[0]};
  m.entries.forEach((e) {
    cb(e.value);
  });
}

void entryEachPF() {
  entryEach<P>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void entryEachPC() {
  entryEach<P>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void entryEachDynF() {
  entryEach<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void entryEachDynC() {
  entryEach<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void entryEachFutF() {
  entryEach<Future<P>>([make(source())], (x) async {
    sink((await x).a);
  });
}

void entryEachFutC() {
  entryEach<Future<P>>([make(source())], (x) async {
    sink((await x).b);
  });
}

void entryFirst<T>(List<T> l, void Function(T) cb) {
  final m = <String, T>{'k': l[0]};
  cb(m.entries.first.value);
}

void entryFirstPF() {
  entryFirst<P>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void entryFirstPC() {
  entryFirst<P>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void entryFirstDynF() {
  entryFirst<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void entryFirstDynC() {
  entryFirst<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void entryFirstFutF() {
  entryFirst<Future<P>>([make(source())], (x) async {
    sink((await x).a);
  });
}

void entryFirstFutC() {
  entryFirst<Future<P>>([make(source())], (x) async {
    sink((await x).b);
  });
}

void entryKey<T>(List<T> l, void Function(T) cb) {
  final m = <T, String>{l[0]: 'k'};
  for (final e in m.entries) {
    cb(e.key);
  }
}

void entryKeyPF() {
  entryKey<P>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void entryKeyPC() {
  entryKey<P>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void entryKeyDynF() {
  entryKey<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void entryKeyDynC() {
  entryKey<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void entryKeyFutF() {
  entryKey<Future<P>>([make(source())], (x) async {
    sink((await x).a);
  });
}

void entryKeyFutC() {
  entryKey<Future<P>>([make(source())], (x) async {
    sink((await x).b);
  });
}

void madeEntry<T>(List<T> l, void Function(T) cb) {
  final e = MapEntry<String, T>('k', l[0]);
  cb(e.value);
}

void madeEntryPF() {
  madeEntry<P>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void madeEntryPC() {
  madeEntry<P>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void madeEntryDynF() {
  madeEntry<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void madeEntryDynC() {
  madeEntry<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void madeEntryFutF() {
  madeEntry<Future<P>>([make(source())], (x) async {
    sink((await x).a);
  });
}

void madeEntryFutC() {
  madeEntry<Future<P>>([make(source())], (x) async {
    sink((await x).b);
  });
}

void keys<T>(List<T> l, void Function(T) cb) {
  final m = <T, String>{l[0]: 'k'};
  for (final x in m.keys) {
    cb(x);
  }
}

void keysPF() {
  keys<P>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void keysPC() {
  keys<P>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void keysDynF() {
  keys<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void keysDynC() {
  keys<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void keysFutF() {
  keys<Future<P>>([make(source())], (x) async {
    sink((await x).a);
  });
}

void keysFutC() {
  keys<Future<P>>([make(source())], (x) async {
    sink((await x).b);
  });
}

void values<T>(List<T> l, void Function(T) cb) {
  final m = <String, T>{'k': l[0]};
  for (final x in m.values) {
    cb(x);
  }
}

void valuesPF() {
  values<P>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void valuesPC() {
  values<P>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void valuesDynF() {
  values<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).a);
  });
}

void valuesDynC() {
  values<dynamic>([P(source(), 'x')], (x) {
    sink((x as P).b);
  });
}

void valuesFutF() {
  values<Future<P>>([make(source())], (x) async {
    sink((await x).a);
  });
}

void valuesFutC() {
  values<Future<P>>([make(source())], (x) async {
    sink((await x).b);
  });
}
