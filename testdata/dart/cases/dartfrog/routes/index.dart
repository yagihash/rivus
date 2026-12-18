import 'package:dart_frog/dart_frog.dart';

Response onRequest(RequestContext context) {
  final q = context.request.uri.queryParameters['q']!;
  return Response(body: '<p>$q</p>');
}
