// The body of an async* function runs where its Stream is listened to: at the `await` of an `await for`, or at the `yield*` of
// another async* generator. cmd/rivus/dart_asyncstar_test.go looks for the edge at each place, by the text of the line, and for
// none at the calls.

Stream<int> gen(int v) async* {
  yield v;
}

// the loop over the call itself
Future<int> direct(int a) async {
  var r = 0;
  await for (final x in gen(a)) {
    r = x;
  }
  return r;
}

// the Stream is kept in a typed local first
Future<int> local(int a) async {
  final Stream<int> kept = gen(a);
  var r = 0;
  await for (final x in kept) {
    r = x;
  }
  return r;
}

// the Stream comes as a parameter
Future<int> consume(Stream<int> given) async {
  var r = 0;
  await for (final x in given) {
    r = x;
  }
  return r;
}

Future<int> passed(int a) => consume(gen(a));

// the Stream is made and not listened to: the body never runs
int made(int a) {
  final Stream<int> unused = gen(a);
  return a;
}

// an async* generator that hands on another one
Stream<int> inner(int v) async* {
  yield v;
}

Stream<int> outer(int v) async* {
  yield* inner(v);
}

Future<int> nested(int a) async {
  var r = 0;
  await for (final x in outer(a)) {
    r = x;
  }
  return r;
}

// the Stream goes to a consumer of the SDK: toList runs the body, so the edge is at that call

Future<List<int>> listed(int a) => gen(a).toList();

// a Stream that is not known
Future<int> unknown(Stream<int> s) async {
  var r = 0;
  await for (final x in s) {
    r = x;
  }
  return r;
}

// a lazy method of the SDK is not a consumer: the call keeps its edge
Stream<int> mapped(int a) => gen(a).map((x) => x + 1);
