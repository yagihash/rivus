// URLs built from a request value, with and without a constant beginning that fixes the host. A function whose name ends in
// Q has an ssrf or open_redirect finding, one that does not has none (cmd/rivus/dart_fixed_url_host_test.go).
import 'dart:io';

import 'package:shelf/shelf.dart';

const api = 'https://api.example.com';

var assigned = 'https://api.example.com/';

void configure(String base) => assigned = base;

class Endpoints {
  static const upload = 'https://upload.example.com/';
}

String q(Request req) => req.url.queryParameters['name']!;

// --- the constant beginning names the host: not a sink

Object parsedQuery(Request req, HttpClient c) {
  final name = q(req);
  return c.getUrl(Uri.parse('https://api.example.com/v2/stats?name=$name'));
}

Object concatPath(Request req, HttpClient c) =>
    c.getUrl(Uri.parse('https://api.example.com/users/' + q(req)));

Object adjacentStrings(Request req, HttpClient c) =>
    c.getUrl(Uri.parse('https://' 'api.example.com/users/${q(req)}'));

Object constantsJoined(Request req, HttpClient c) =>
    c.getUrl(Uri.parse('$api/users/${q(req)}'));

Object staticConstant(Request req, HttpClient c) =>
    c.getUrl(Uri.parse('${Endpoints.upload}${q(req)}'));

Object tryParsed(Request req, HttpClient c) =>
    c.getUrl(Uri.tryParse('https://api.example.com/${q(req)}')!);

Object redirect(Request req) =>
    Response.found('https://app.example.com/next?to=${q(req)}');

Object redirectUri(Request req) =>
    Response.seeOther(Uri.parse('https://app.example.com/${q(req)}'));

// --- the host can still be changed by the value: a sink, as before

Object noSeparatorQ(Request req, HttpClient c) =>
    c.getUrl(Uri.parse('https://api.example.com${q(req)}'));

Object insideTheHostQ(Request req, HttpClient c) =>
    c.getUrl(Uri.parse('https://${q(req)}.example.com/'));

Object noSchemeQ(Request req) => Response.found('/${q(req)}');

Object wholeValueQ(Request req, HttpClient c) => c.getUrl(Uri.parse(q(req)));

Object assignedBaseQ(Request req, HttpClient c) =>
    c.getUrl(Uri.parse('$assigned${q(req)}'));

Object rangeQ(Request req, HttpClient c) =>
    c.getUrl(Uri.parse('https://api.example.com/${q(req)}', 24));

Object rewrittenQ(Request req, HttpClient c) => c.getUrl(Uri.parse(
    'https://api.example.com/${q(req)}'.replaceFirst('https://api.example.com/', '')));

// the host of the request is the client's Host header, not a constant of the program
Object httpsRedirectQ(Request req) =>
    Response.movedPermanently(req.requestedUri.replace(scheme: 'https'));
