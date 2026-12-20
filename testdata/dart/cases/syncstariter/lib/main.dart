// The body of a sync* function runs where its Iterable is iterated, not where the function is called (G16 手順 4):
// cmd/rivus/dart_syncstar_test.go looks for the edge at each loop, by the text of the line, and for none at the calls.

Iterable<int> gen(int v) sync* {
  yield v;
}

// the loop over the call itself
int direct(int a) {
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  return r;
}

// the Iterable is kept in a typed local first
int local(int a) {
  final Iterable<int> kept = gen(a);
  var r = 0;
  for (final x in kept) {
    r = x;
  }
  return r;
}

// the Iterable comes as a parameter
int consume(Iterable<int> given) {
  var r = 0;
  for (final x in given) {
    r = x;
  }
  return r;
}

int passed(int a) => consume(gen(a));

// the Iterable is made and not iterated: the body never runs
int made(int a) {
  final Iterable<int> unused = gen(a);
  return a;
}

// a local sync* function, and one that hands on the elements of another (yield*)
int nested(int a) {
  Iterable<int> inner(int v) sync* {
    yield v;
  }

  Iterable<int> outer(int v) sync* {
    yield* inner(v);
  }

  final Iterable<int> both = outer(a);
  var r = 0;
  for (final x in both) {
    r = x;
  }
  return r;
}

// an Iterable that is not known (it is read from a field): the loop says it does not know
class Holder {
  Holder(this.items);
  final Iterable<int> items;
}

int fromField(Holder h) {
  var r = 0;
  for (final x in h.items) {
    r = x;
  }
  return r;
}

// the Iterable is given to a function without a body (toList runs the body there): the call keeps its edge
List<int> listed(int a) => gen(a).toList();

// the elements of a sync* function handed on with yield* by one whose Iterable goes to toList: the body of the inner one runs
// in toList too, so the call of it keeps its edge
Iterable<int> handedInner(int v) sync* {
  yield v;
}

Iterable<int> handedOuter(int v) sync* {
  yield* handedInner(v);
}

List<int> handedListed(int a) => handedOuter(a).toList();

// a lazy method of the SDK is not a consumer: the call keeps its edge
Iterable<int> mapped(int a) => gen(a).map((x) => x + 1);
