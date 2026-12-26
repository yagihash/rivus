// A stand-in of package:shelf's Response (the constructors the fixture calls).
class Response {
  Response.ok(Object? body, {Map<String, Object>? headers});
  Response.badRequest({Object? body, Map<String, Object>? headers});
  Response.found(Object location, {Object? body, Map<String, Object>? headers});
}
