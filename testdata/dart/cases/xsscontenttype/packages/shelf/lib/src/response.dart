// A stand-in of package:shelf's Response (the constructors the fixture calls).
class Response {
  Response(int statusCode, {Object? body, Map<String, Object>? headers});
  Response.ok(Object? body, {Map<String, Object>? headers});
  Response.badRequest({Object? body, Map<String, Object>? headers});
  Response.internalServerError({Object? body, Map<String, Object>? headers});
}
