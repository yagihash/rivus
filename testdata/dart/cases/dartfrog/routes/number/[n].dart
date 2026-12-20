import 'package:dart_frog/dart_frog.dart';

// no finding by default: a path argument turned into a number (the default numeric stop) is not text that a browser runs;
// under -numeric-taint it is a finding
Response onRequest(RequestContext context, String n) {
  return Response(body: '${int.parse(n)}');
}
