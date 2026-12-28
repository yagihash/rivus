// A function value given to a function of the core libraries that has no model row is taken to be called by it, so the
// call graph has an implicit edge to it. A function with a row is as the row says.

import 'dart:io';

Map<String, String> one(String q) => {'k': q};

String run(String k, String v) {
  Process.run('sh', ['-c', v]);
  return v;
}

// no row: the closure is called
void closure(String q) {
  one(q).updateAll((k, v) {
    Process.run('sh', ['-c', v]);
    return v;
  });
}

// no row: the named function is called
void tearOff(String q) {
  one(q).updateAll(run);
}

// no row: the function of a variable is called
void variable(String q) {
  final f = (String k, String v) {
    Process.run('sh', ['-c', v]);
    return v;
  };
  one(q).updateAll(f);
}

// no row, and the function is not known: the call may run more
void parameter(String q, String Function(String, String) f) {
  one(q).updateAll(f);
}

// a row: the closure is called, as the row says
void withRow(String q) {
  [q].forEach((v) {
    Process.run('sh', ['-c', v]);
  });
}

// a row that says nothing moves: the function is not called
void noMoves(String q) {
  identical(() {
    Process.run('sh', ['-c', q]);
  }, q);
}

Future<void> main() async {
  final server = await HttpServer.bind('localhost', 80);
  await for (final HttpRequest r in server) {
    final q = r.uri.queryParameters['a']!;
    closure(q);
    tearOff(q);
    variable(q);
    parameter(q, run);
    withRow(q);
    noMoves(q);
  }
}
