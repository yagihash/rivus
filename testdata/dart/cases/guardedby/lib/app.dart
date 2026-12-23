// Checks of a request value before a file is opened (Finding.GuardedBy). A function whose name ends in G has a check that
// returns or throws before the sink, one that does not has none (cmd/rivus/guardedby_test.go).
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:shelf/shelf.dart';

const root = '/srv/files';

Object? isWithinG(Request req) {
  final fsPath = p.join(root, req.url.queryParameters['name']!);
  if (!p.isWithin(root, fsPath)) return null;
  return File(fsPath);
}

Object? throwsG(Request req) {
  final n = req.url.queryParameters['name']!;
  if (n.contains('..')) {
    throw ArgumentError('bad name');
  }
  return Directory(n);
}

Object plain(Request req) => File(req.url.queryParameters['name']!);

Object after(Request req) {
  final n = req.url.queryParameters['name']!;
  final f = File(n);
  if (n.contains('..')) return 'bad';
  return f;
}

Object noReturn(Request req) {
  final n = req.url.queryParameters['name']!;
  if (n.contains('..')) print('bad');
  return File(n);
}

Object? otherValue(Request req, bool closed) {
  final n = req.url.queryParameters['name']!;
  if (closed) return null;
  return File(n);
}
