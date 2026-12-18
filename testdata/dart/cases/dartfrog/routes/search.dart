import 'package:dart_frog/dart_frog.dart';
import 'package:sqlite3/sqlite3.dart';

// the query of the request is the text of the statement: a sql_injection finding
Response onRequest(RequestContext context) {
  final q = context.request.uri.queryParameters['q']!;
  final db = sqlite3.openInMemory();
  db.select("select * from items where name = '$q'");
  return Response.json(body: {'ok': true});
}
