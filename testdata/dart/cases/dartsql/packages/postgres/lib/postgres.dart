class Result {}

class Statement {}

class Sql {
  factory Sql(String sql, {List<Type>? types}) = SqlImpl.direct;
  factory Sql.indexed(String sql, {String substitution}) = SqlImpl.indexed;
  factory Sql.named(String sql, {String substitution}) = SqlImpl.named;
}

class SqlImpl implements Sql {
  SqlImpl.direct(this.sql, {List<Type>? types});
  SqlImpl.indexed(this.sql, {String substitution = '@'});
  SqlImpl.named(this.sql, {String substitution = '@'});
  final String sql;
}

abstract class Session {
  Future<Statement> prepare(Object query);
  Future<Result> execute(Object query, {Object? parameters, bool ignoreRows = false});
}

abstract class Connection implements Session {
  Future<R> run<R>(Future<R> Function(Session session) fn);
}
