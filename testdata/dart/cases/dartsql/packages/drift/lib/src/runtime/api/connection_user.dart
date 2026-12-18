class Variable<T> {
  const Variable(this.value);
  final T? value;
}

class QueryRow {}

class Selectable<T> {
  Future<List<T>> get() async => [];
}

abstract class DatabaseConnectionUser {
  Future<int> customUpdate(String query, {List<Variable> variables = const []}) async => 0;
  Future<int> customInsert(String query, {List<Variable> variables = const []}) async => 0;
  Future<List<QueryRow>> customWriteReturning(String query, {List<Variable> variables = const []}) async => [];
  Selectable<QueryRow> customSelect(String query, {List<Variable> variables = const []}) => Selectable();
  Future<void> customStatement(String statement, [List<dynamic>? args]) async {}
}

abstract class GeneratedDatabase extends DatabaseConnectionUser {}
