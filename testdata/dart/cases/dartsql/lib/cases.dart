// A function whose name ends in Q has a sql_injection finding (the SQL text is a line of stdin), one that does not has none
// (cmd/rivus/dart_sql_test.go). The parameters of a statement are not the SQL text; a constant and a number (the default numeric stop)
// are not input that changes the statement.
import 'dart:io';

import 'package:drift/drift.dart';
import 'package:mysql1/mysql1.dart';
import 'package:mysql_client/mysql_client.dart';
import 'package:postgres/postgres.dart';
import 'package:sqlite3/sqlite3.dart';

String input() => stdin.readLineSync()!;

// sqlite3
void sqliteExecuteQ() => sqlite3.openInMemory().execute('delete from t where a = ${input()}');
void sqliteSelectQ() => sqlite3.openInMemory().select('select * from t where a = ${input()}');
void sqlitePrepareQ() => sqlite3.openInMemory().prepare('select * from t where a = ${input()}');
void sqlitePrepareMultipleQ() => sqlite3.openInMemory().prepareMultiple('select 1; select ${input()}');
void sqliteCommonSelectQ(CommonDatabase db) => db.select('select ${input()}');
void sqliteParams() => sqlite3.openInMemory().select('select * from t where a = ?', [input()]);
void sqliteParamsPrepare() => sqlite3.openInMemory().prepare('select * from t where a = ?').select([input()]);
void sqliteConstant() => sqlite3.openInMemory().execute('delete from t');
void sqliteNumber() => sqlite3.openInMemory().select('select * from t where a = ${int.parse(input())}');

// postgres
Future<void> pgExecuteQ(Connection c) => c.execute('select * from t where a = ${input()}');
Future<void> pgPrepareQ(Connection c) => c.prepare('select * from t where a = ${input()}');
Future<void> pgSessionExecuteQ(Session s) => s.execute('select ${input()}');
Future<void> pgSqlNamedQ(Connection c) => c.execute(Sql.named('select * from t where a = ${input()}'));
Future<void> pgSqlIndexedQ(Connection c) => c.execute(Sql.indexed('select * from t where a = ${input()}'));
Future<void> pgSqlQ(Connection c) => c.execute(Sql('select * from t where a = ${input()}'));
Future<void> pgParams(Connection c) => c.execute(Sql.named('select * from t where a = @a'), parameters: {'a': input()});
Future<void> pgParamsIndexed(Connection c) => c.execute('select * from t where a = \$1', parameters: [input()]);
Future<void> pgConstant(Connection c) => c.execute('select 1');
Future<void> pgNumber(Connection c) => c.execute('select * from t where a = ${int.parse(input())}');

// mysql1
Future<void> mysql1QueryQ(MySqlConnection c) => c.query('select * from t where a = ${input()}');
Future<void> mysql1QueryMultiQ(MySqlConnection c) => c.queryMulti('insert into t values (${input()})', [[1]]);
Future<void> mysql1TxQueryQ(TransactionContext c) => c.query('select * from t where a = ${input()}');
Future<void> mysql1Params(MySqlConnection c) => c.query('select * from t where a = ?', [input()]);
Future<void> mysql1Constant(MySqlConnection c) => c.query('select 1');
Future<void> mysql1Number(MySqlConnection c) => c.query('select * from t where a = ${int.parse(input())}');

// mysql_client
Future<void> mysqlClientExecuteQ(MySQLConnection c) => c.execute('select * from t where a = ${input()}');
Future<void> mysqlClientPrepareQ(MySQLConnection c) => c.prepare('select * from t where a = ${input()}');
Future<void> mysqlClientPoolExecuteQ(MySQLConnectionPool p) => p.execute('select * from t where a = ${input()}');
Future<void> mysqlClientParams(MySQLConnection c) => c.execute('select * from t where a = :a', {'a': input()});
Future<void> mysqlClientPrepareParams(MySQLConnection c) async => (await c.prepare('select * from t where a = ?')).execute([input()]);
Future<void> mysqlClientConstant(MySQLConnection c) => c.execute('select 1');
Future<void> mysqlClientNumber(MySQLConnection c) => c.execute('select * from t where a = ${int.parse(input())}');

// drift: only the API that takes the text of a statement
class Db extends GeneratedDatabase {}

Future<void> driftCustomSelectQ(Db db) => db.customSelect('select * from t where a = ${input()}').get();
Future<void> driftCustomStatementQ(Db db) => db.customStatement('delete from t where a = ${input()}');
Future<void> driftCustomUpdateQ(Db db) => db.customUpdate('update t set a = ${input()}');
Future<void> driftCustomInsertQ(Db db) => db.customInsert('insert into t values (${input()})');
Future<void> driftCustomWriteReturningQ(Db db) => db.customWriteReturning('insert into t values (${input()}) returning *');
void driftBatchCustomStatementQ(Batch b) => b.customStatement('delete from t where a = ${input()}');
Future<void> driftVariables(Db db) => db.customSelect('select * from t where a = ?', variables: [Variable(input())]).get();
Future<void> driftStatementArgs(Db db) => db.customStatement('delete from t where a = ?', [input()]);
Future<void> driftConstant(Db db) => db.customSelect('select 1').get();
Future<void> driftNumber(Db db) => db.customStatement('delete from t where a = ${int.parse(input())}');
