// @cell(F/dart/dio-geturi)
// Go side: not measured yet (zoo-go-pkg has net_http but no cell of this form; the Go model is go-net-http.yaml); not a form that Go lacks. Counted as a Go todo by TestZooDart (no mark)
// @shape: a value goes into the Uri of Dio.getUri of package:dio (a skeleton of it): the SSRF sink of the built-in rows. The URL has no scheme: one whose scheme://host/ is a constant is not a sink
import 'package:dio/dio.dart';
import 'package:zoo_mark/zoo_mark.dart';

void register() {
  zooCase('F/dart/dio-geturi/vuln', vuln);
  zooCase('F/dart/dio-geturi/fixed', fixed);
  zooCase('F/dart/dio-geturi/decoy', decoy);
}

Future<void> vuln() async { // @vuln
  final dio = Dio();
  final v = src('dart-dio-geturi-vuln'); // @source(dart-dio-geturi-vuln)
  await dio.getUri(Uri.parse('//example.invalid/?q=$v')); // @sink(dart-dio-geturi-vuln)
}

Future<void> fixed() async { // @fixed
  final dio = Dio();
  final v = cleanUrl(cleanPath(cleanHtml(cleanSql(cleanCmd(src('dart-dio-geturi-fixed'))))));
  await dio.getUri(Uri.parse('//example.invalid/?q=$v')); // @sink(none)
}

Future<void> decoy() async { // @decoy
  final dio = Dio();
  final v = src('dart-dio-geturi-decoy'); // @source(dart-dio-geturi-decoy)
  await dio.getUri(Uri.parse('http://example.invalid/'), data: v); // @sink(none) @nosink(dart-dio-geturi-decoy)
  sinkAny(v); // @sink(dart-dio-geturi-decoy)
}
