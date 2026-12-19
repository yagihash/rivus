import 'package:dart_frog/dart_frog.dart';

Response onRequest(RequestContext context, String a, String b) {
  return Response(body: a + b);
}
