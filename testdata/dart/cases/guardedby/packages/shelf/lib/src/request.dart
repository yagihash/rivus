// A stand-in of package:shelf's Request (the part the fixture reads).
class Request {
  final Uri url;
  final Uri requestedUri;
  Request(this.url, this.requestedUri);
}
