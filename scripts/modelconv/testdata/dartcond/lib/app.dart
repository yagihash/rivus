// The body of each response is the request's query. `ok` takes it as an argument and `badRequest` by name. The
// Content-Type is one that takes the xss sink away (Json), one that keeps it (Html) or one that cannot be read
// (Unread). `found` has two categories.
//
// app.jsonl is what the Dart extractor writes for this package (after `dart pub get`), so that the test runs without
// Dart: `rivus-dart . > app.jsonl`, run in testdata/dartcond. Write it again after a change to this file.
import 'package:shelf/shelf.dart';

String q(Request r) => r.url.queryParameters['q']!;

Response argJson(Request r) => Response.ok(q(r), headers: {'Content-Type': 'application/json'});
Response argHtml(Request r) => Response.ok(q(r), headers: {'Content-Type': 'text/html'});
Response argUnread(Request r, Map<String, Object> h) => Response.ok(q(r), headers: h);
Response namedJson(Request r) => Response.badRequest(body: q(r), headers: {'Content-Type': 'application/json'});
Response namedHtml(Request r) => Response.badRequest(body: q(r), headers: {'Content-Type': 'text/html'});
Response namedUnread(Request r, Map<String, Object> h) => Response.badRequest(body: q(r), headers: h);
Response foundJson(Request r) => Response.found(q(r), body: q(r), headers: {'Content-Type': 'application/json'});
Response foundHtml(Request r) => Response.found(q(r), body: q(r), headers: {'Content-Type': 'text/html'});
