import 'connection.dart';

class MySQLConnectionPool {
  Future<IResultSet> execute(String query, [Map<String, dynamic>? params, bool iterable = false]) async => IResultSet();
  Future<PreparedStmt> prepare(String query, [bool iterable = false]) async => PreparedStmt();
}
