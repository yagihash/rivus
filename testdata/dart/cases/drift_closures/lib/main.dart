// A closure that is called with a function value the caller gives it: the analysis follows the call of `w`, and the graph
// must have the edge too.
import 'dart:io';
import 'package:shelf/shelf.dart';

void writeA(String p) => File(p).writeAsStringSync('a');
void writeB(String p) => File(p).writeAsStringSync('b');
void writeC(String p) => File(p).writeAsStringSync('c');

class Holder { final void Function(String) f = writeC; }

Future<Response> handle(Request r) async {
  final p = r.url.queryParameters['p']!;
  [writeA].forEach((w) => w(p));
  for (final w in [writeB]) { w(p); }
  Holder().f(p);
  return Response.ok('');
}

void main() => print(handle);
