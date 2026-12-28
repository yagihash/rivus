// A function whose name ends in Q has a finding, one whose name ends in CSS a css_injection finding, one that is
// neither has none (cmd/rivus/dart_frog_test.go). The handlers are the
// routes of routes/; what they do with the request is here, so that each case has a name of its own.
import 'dart:convert';

import 'package:dart_frog/dart_frog.dart';

Response queryQ(RequestContext context) => Response(body: context.request.uri.queryParameters['q']!);
Response urlQ(RequestContext context) => Response(body: context.request.url.queryParameters['q']!);
Response headerQ(RequestContext context) => Response(body: context.request.headers['x-name']!);
Future<Response> bodyQ(RequestContext context) async => Response(body: await context.request.body());
Future<Response> jsonQ(RequestContext context) async {
  final data = await context.request.json() as Map<String, dynamic>;
  return Response(body: data['name'] as String);
}

Future<Response> formQ(RequestContext context) async {
  final form = await context.request.formData();
  return Response(body: form.fields['name']!);
}

Response bytesQ(RequestContext context) => Response.bytes(body: utf8.encode(context.request.uri.queryParameters['q']!));
Response redirectQ(RequestContext context) => Response.movedPermanently(location: context.request.uri.queryParameters['next']!);

// text/css: css_injection and no xss
Response queryCSS(RequestContext context) =>
    Response(body: context.request.uri.queryParameters['q']!, headers: {'Content-Type': 'text/css'});
Response bytesCSS(RequestContext context) => Response.bytes(
    body: utf8.encode(context.request.uri.queryParameters['q']!), headers: {'content-type': 'text/css; charset=utf-8'});
// an unknown type and HTML stay xss
Response htmlHeaderQ(RequestContext context) =>
    Response(body: context.request.uri.queryParameters['q']!, headers: {'Content-Type': 'text/html'});

// no finding: Response.json says its own Content-Type, and a body that says a Content-Type that is not HTML
Response jsonResponse(RequestContext context) => Response.json(body: {'q': context.request.uri.queryParameters['q']});
Response jsonHeader(RequestContext context) =>
    Response(body: context.request.uri.queryParameters['q']!, headers: {'Content-Type': 'application/json'});
// no finding: nothing from the request reaches the body, and a number (-numeric-taint) is not text that a browser runs
Response pdfHeader(RequestContext context) =>
    Response(body: context.request.uri.queryParameters['q']!, headers: {'Content-Type': 'application/pdf'});
Response constant(RequestContext context) => Response(body: '<p>hello</p>');
Response number(RequestContext context) => Response(body: '${int.parse(context.request.uri.queryParameters['n']!)}');
// the String parameters that come with the context are the path of a route (routes/), not those of a helper that is given the context
Response helperPath(RequestContext context, String id) => Response(body: '<p>$id</p>');
// a function that does not take the context does not get a source from its String parameter
Response notAHandler(String id) => Response(body: id);
