// The project implements members of types of the SDK. A value of the SDK goes through the SDK's own implementation of the
// member, which is not code that is read: it must still come out. Each function that has a sink is one shape.
String source() => '';
void sink(String s) {}
String sinkBoth(String k, String v) => v;

// --- the classes of the project ---------------------------------------------

// an iterator that never gives what it was made with: nothing in the project hands on the value of an iterator of the SDK
class Fixed implements Iterator<String> {
  final String v;
  Fixed(this.v);
  String get current => 'fixed';
  bool moveNext() => true;
}

class FixedItems extends Iterable<String> {
  final String v;
  FixedItems(this.v);
  Iterator<String> get iterator => Fixed(v);
}

class MySet implements Set<String> {
  String? lookup(Object? o) => 'k';
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

class MyList implements List<String> {
  Map<int, String> asMap() => const {};
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

class MyPattern implements Pattern {
  Iterable<Match> allMatches(String s, [int start = 0]) => const [];
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

class MyUri implements Uri {
  String toFilePath({bool? windows}) => 'k';
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

class MyMap implements Map<String, String> {
  void updateAll(String update(String k, String v)) {}
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

class MyStream implements Stream<String> {
  Stream<String> takeWhile(bool test(String e)) => const Stream.empty();
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

// --- an element of the SDK's iterators --------------------------------------

void mapEntries() {
  final m = {'k': source()};
  for (final n in m.entries) {
    sink(n.value);
  }
}

void mapValues() {
  final m = {'k': source()};
  for (final n in m.values) {
    sink(n);
  }
}

void mapped() {
  for (final n in [source()].map((e) => e)) {
    sink(n);
  }
}

void byHand() {
  final it = [source()].iterator;
  while (it.moveNext()) {
    sink(it.current);
  }
}

void listFor() {
  for (final n in [source()]) {
    sink(n);
  }
}

void setFor() {
  for (final n in {source()}) {
    sink(n);
  }
}

void splitFor() {
  for (final n in source().split(',')) {
    sink(n);
  }
}

void listForEach() {
  [source()].forEach((n) => sink(n));
}

// --- other members: the value comes out of the receiver, or of an argument ---

void setLookup() => sink({source()}.lookup('x')!);

void listAsMap() => sink([source()].asMap()[0]!);

void patternAllMatches() {
  final Pattern p = 'a';
  for (final m in p.allMatches(source())) {
    sink(m.group(0)!);
  }
}

void uriToFilePath() => sink(Uri.file(source()).toFilePath());

// --- a function that is given to the member: the SDK's implementations call it

void updateAllCb() {
  final m = {'k': source()};
  m.updateAll((k, v) {
    sink(v);
    return v;
  });
}

void takeWhileCb() {
  Stream.value(source()).takeWhile((v) {
    sink(v);
    return true;
  });
}

// a sink that is given by name: it is a sink at the call that is given it
void updateAllSink() {
  final m = {'k': source()};
  m.updateAll(sinkBoth);
}

// --- iterators of the project ------------------------------------------------

// a false positive that the call says: its static type is the SDK's Iterator, so the SDK's implementations are guessed
void ownFixed() {
  for (final n in FixedItems(source())) {
    sink(n);
  }
}

// no value to give: no finding
void ownClean() {
  for (final n in FixedItems('a')) {
    sink(n);
  }
}

// the receiver is a class of the project for the code: its body alone is followed, and there is no finding
void ownTyped() {
  final it = Fixed(source());
  while (it.moveNext()) {
    sink(it.current);
  }
}
