// A stand-in of package:shelf's Response (the constructors the fixture calls).
class Response {
  Response(int statusCode, {Object? body, Map<String, Object>? headers});
  Response.ok(Object? body, {Map<String, Object>? headers});
  Response.badRequest({Object? body, Map<String, Object>? headers});
  Response.internalServerError({Object? body, Map<String, Object>? headers});
  Response.movedPermanently(Object location, {Object? body, Map<String, Object>? headers});
  Response.found(Object location, {Object? body, Map<String, Object>? headers});
  Response.seeOther(Object location, {Object? body, Map<String, Object>? headers});
  Response.unauthorized(Object? body, {Map<String, Object>? headers});
  Response.forbidden(Object? body, {Map<String, Object>? headers});
  Response.notFound(Object? body, {Map<String, Object>? headers});
}
