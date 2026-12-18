class Result {}

class MySqlConnection {
  Future<Result> query(String sql, [List<Object?>? values]) async => Result();
  Future<List<Result>> queryMulti(String sql, Iterable<List<Object?>> values) async => [];
  Future<dynamic> transaction(Future<dynamic> Function(TransactionContext) queryBlock) async {}
}

class TransactionContext {
  Future<Result> query(String sql, [List<Object?>? values]) async => Result();
  Future<List<Result>> queryMulti(String sql, Iterable<List<Object?>> values) async => [];
}
