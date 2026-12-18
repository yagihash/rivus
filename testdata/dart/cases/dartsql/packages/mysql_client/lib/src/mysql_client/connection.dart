class IResultSet {}

class PreparedStmt {
  Future<IResultSet> execute(List<dynamic> params) async => IResultSet();
}

class MySQLConnection {
  Future<IResultSet> execute(String query, [Map<String, dynamic>? params, bool iterable = false]) async => IResultSet();
  Future<PreparedStmt> prepare(String query, [bool iterable = false]) async => PreparedStmt();
}
