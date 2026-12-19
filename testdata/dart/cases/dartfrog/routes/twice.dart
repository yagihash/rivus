import 'package:dart_frog/dart_frog.dart';

// two parameters of the context type: the path argument is one source, and the call has one finding
Response onRequest(RequestContext context, RequestContext again, String id) {
  return Response(body: '<p>$id</p>');
}
