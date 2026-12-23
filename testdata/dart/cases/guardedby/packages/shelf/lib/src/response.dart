// A stand-in of package:shelf's Response (the redirects the fixture calls).
class Response {
  Response.found(Object location);
  Response.movedPermanently(Object location);
  Response.seeOther(Object location);
}
