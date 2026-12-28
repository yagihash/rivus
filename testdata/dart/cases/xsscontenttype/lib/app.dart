// A function whose name ends in Q has an xss finding (the body is the request's query), one whose name ends in CSS
// a css_injection finding, any other none
// (cmd/rivus/dart_xss_contenttype_test.go). The Content-Type that is a constant of a kind that is not HTML takes the sink away;
// all the rest (HTML, SVG, XML, an unknown type, no Content-Type, a value that is not a constant, a map from elsewhere) keeps it.
import 'package:shelf/shelf.dart';

const jsonHeaders = {'Content-Type': 'application/json'};
const cssHeaders = {'Content-Type': 'text/css'};
final finalJson = {'content-type': 'application/json; charset=utf-8'};
final htmlHeaders = {'Content-Type': 'text/html'};
final reassigned = {'Content-Type': 'application/json'};
final viaAlias = {'Content-Type': 'application/json'};
final viaAliasInline = {'Content-Type': 'application/json'};
final viaMethodAlias = {'Content-Type': 'application/json'};
Map<String, Object> mutated = {'Content-Type': 'application/json'};

Map<String, Object> makeHeaders() => {'Content-Type': 'application/json'};

String q(Request r) => r.url.queryParameters['q']!;

Response inlineJson(Request r) => Response.ok(q(r), headers: {'Content-Type': 'application/json'});
Response inlineLowerCharset(Request r) => Response.ok(q(r), headers: {'content-type': 'text/plain; charset=utf-8'});
Response inlinePng(Request r) => Response.ok(q(r), headers: {'Content-Type': 'image/png'});
Response inlineAudio(Request r) => Response.ok(q(r), headers: {'Content-Type': 'audio/mpeg'});
Response inlineVndJson(Request r) => Response.ok(q(r), headers: {'Content-Type': 'application/problem+json'});
Response inlineBadRequest(Request r) => Response.badRequest(body: q(r), headers: {'Content-Type': 'application/json'});
Response inlineNew(Request r) => Response(200, body: q(r), headers: {'Content-Type': 'text/csv'});
Response inlineConst(Request r) => Response.ok(q(r), headers: const {'Content-Type': 'application/json'});
Response viaConst(Request r) => Response.ok(q(r), headers: jsonHeaders);
Response viaFinal(Request r) => Response.ok(q(r), headers: finalJson);
// the map is a local variable, not the call's own argument: not read, so the sink stays
Response viaLocalQ(Request r) {
  final h = {'Content-Type': 'application/json'};
  return Response.ok(q(r), headers: h);
}

Response inlineHtmlQ(Request r) => Response.ok(q(r), headers: {'Content-Type': 'text/html'});
Response inlineHtmlCharsetQ(Request r) => Response.ok(q(r), headers: {'content-type': 'Text/HTML; charset=utf-8'});
Response inlineSvgQ(Request r) => Response.ok(q(r), headers: {'Content-Type': 'image/svg+xml'});
Response inlineXhtmlQ(Request r) => Response.ok(q(r), headers: {'Content-Type': 'application/xhtml+xml'});
Response inlineXmlQ(Request r) => Response.ok(q(r), headers: {'Content-Type': 'text/xml'});
Response inlineUnknownQ(Request r) => Response.ok(q(r), headers: {'Content-Type': 'application/x-whatever'});
Response noHeadersQ(Request r) => Response.ok(q(r));
Response noContentTypeQ(Request r) => Response.ok(q(r), headers: {'X-Other': 'application/json'});
Response nonConstValueQ(Request r) => Response.ok(q(r), headers: {'content-type': q(r)});
Response viaCallQ(Request r) => Response.ok(q(r), headers: makeHeaders());
Response viaHtmlConstQ(Request r) => Response.ok(q(r), headers: htmlHeaders);
Response viaParamQ(Request r, Map<String, Object> h) => Response.ok(q(r), headers: h);
Response viaMutatedQ(Request r) => Response.ok(q(r), headers: mutated);
Response viaMutatedElemQ(Request r) => Response.ok(q(r), headers: reassigned);
Response badRequestHtmlQ(Request r) => Response.badRequest(body: q(r), headers: {'Content-Type': 'text/html'});
Response badRequestPlainQ(Request r) => Response.badRequest(body: q(r));
Response viaAliasMutatedQ(Request r) => Response.ok(q(r), headers: viaAlias);
Response viaAliasInlineMutatedQ(Request r) => Response.ok(q(r), headers: viaAliasInline);
Response viaMethodAliasMutatedQ(Request r) => Response.ok(q(r), headers: viaMethodAlias);
Response ctypeMixedQ(Request r) => Response.ok(q(r), headers: {'Content-Type': 'application/json', 'content-type': 'text/html'});

// text/css: css_injection and no xss, at every constructor that has the condition
Response newCSS(Request r) => Response(200, body: q(r), headers: {'Content-Type': 'text/css'});
Response okCSS(Request r) => Response.ok(q(r), headers: {'content-type': 'Text/CSS; charset=utf-8'});
Response okConstCSS(Request r) => Response.ok(q(r), headers: cssHeaders);
Response movedPermanentlyCSS(Request r) => Response.movedPermanently('/a', body: q(r), headers: {'Content-Type': 'text/css'});
Response foundCSS(Request r) => Response.found('/a', body: q(r), headers: {'Content-Type': 'text/css'});
Response seeOtherCSS(Request r) => Response.seeOther('/a', body: q(r), headers: {'Content-Type': 'text/css'});
Response badRequestCSS(Request r) => Response.badRequest(body: q(r), headers: {'Content-Type': 'text/css'});
Response internalServerErrorCSS(Request r) => Response.internalServerError(body: q(r), headers: {'Content-Type': 'text/css'});
Response unauthorizedCSS(Request r) => Response.unauthorized(q(r), headers: {'Content-Type': 'text/css'});
Response forbiddenCSS(Request r) => Response.forbidden(q(r), headers: {'Content-Type': 'text/css'});
Response notFoundCSS(Request r) => Response.notFound(q(r), headers: {'Content-Type': 'text/css'});

// a map that says both text/css and another safe type is css_injection
Response ctypeMixedCSS(Request r) => Response.ok(q(r), headers: {'Content-Type': 'application/json', 'content-type': 'text/css'});

void touch() {
  final h = viaAlias;
  h['Content-Type'] = 'text/html';
  Map<String, Object> g = viaAliasInline;
  g = g;
  g['Content-Type'] = 'text/html';
  final m = viaMethodAlias;
  m.addAll({'Content-Type': 'text/html'});
  mutated = {'Content-Type': 'text/html'};
  reassigned['x'] = 'y';
}
