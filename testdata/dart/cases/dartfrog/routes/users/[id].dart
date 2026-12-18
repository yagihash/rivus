import 'package:dart_frog/dart_frog.dart';
import 'package:sqlite3/sqlite3.dart';

// no finding: the path argument is a bound parameter, and a number (the default numeric stop) in the text
Response onRequest(RequestContext context, String id) {
  final db = sqlite3.openInMemory();
  db.select('select * from users where id = ?', [id]);
  db.select('select * from users where id = ${int.parse(id)}');
  return Response.json(body: {'ok': true});
}
