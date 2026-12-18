class ResultSet {}

abstract class CommonPreparedStatement {
  ResultSet select([List<Object?> parameters = const []]);
  void execute([List<Object?> parameters = const []]);
}

abstract class CommonDatabase {
  void execute(String sql, [List<Object?> parameters = const []]);
  ResultSet select(String sql, [List<Object?> parameters = const []]);
  CommonPreparedStatement prepare(String sql, {bool persistent = false, bool vtab = true, bool checkNoTail = false});
  List<CommonPreparedStatement> prepareMultiple(String sql, {bool persistent = false, bool vtab = true});
}
