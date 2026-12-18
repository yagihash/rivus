import '../database.dart';

abstract class PreparedStatement extends CommonPreparedStatement {}

abstract class Database extends CommonDatabase {
  @override
  PreparedStatement prepare(String sql, {bool persistent = false, bool vtab = true, bool checkNoTail = false});
  @override
  List<PreparedStatement> prepareMultiple(String sql, {bool persistent = false, bool vtab = true});
}

class _Db implements Database {
  @override
  void execute(String sql, [List<Object?> parameters = const []]) {}
  @override
  ResultSet select(String sql, [List<Object?> parameters = const []]) => ResultSet();
  @override
  PreparedStatement prepare(String sql, {bool persistent = false, bool vtab = true, bool checkNoTail = false}) => throw UnimplementedError();
  @override
  List<PreparedStatement> prepareMultiple(String sql, {bool persistent = false, bool vtab = true}) => [];
}

final sqlite3 = _Sqlite3();

class _Sqlite3 {
  Database openInMemory() => _Db();
}
