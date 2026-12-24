// Adapters that wrap one another, as those of a database package do: each transact calls the one of the adapter it
// holds, through the same interface, with its own closure around the callback; and a queryMany gives to it a closure
// that captured its parameters.
import 'dart:async';

String source() => '';
void sink(Object? v) {}

abstract class Executor {
  Stream<String> query(String sql);
}

abstract class Transaction extends Executor {
  Future<T> transact<T>(Future<T> Function(Transaction tx) fn);
}

abstract class Adapter extends Executor {
  Future<T> transact<T>(Future<T> Function(Transaction tx) fn);

  Stream<String> queryMany(String sql, Iterable<String> params) {
    final c = StreamController<String>();
    c.onListen = () async {
      try {
        await transact((tx) async {
          for (final p in params) {
            if (c.isClosed) {
              break;
            }
            await c.addStream(tx.query(sql + p), cancelOnError: true);
          }
        });
      } catch (error, stackTrace) {
        if (!c.isClosed) {
          c.addError(error, stackTrace);
        }
      } finally {
        if (!c.isClosed) {
          await c.close();
        }
      }
    };
    return c.stream;
  }
}

class Connection extends Adapter {
  @override
  Stream<String> query(String sql) async* {
    sink(sql);
  }

  @override
  int _savepoint = 0;

  @override
  Future<T> transact<T>(Future<T> Function(Transaction tx) fn) async {
    final tx = ConnectionTransaction(this);
    try {
      return await fn(tx);
    } finally {
      tx._closed = true;
      _savepoint++;
    }
  }
}

class ConnectionTransaction extends Transaction {
  final Executor _conn;

  bool _closed = false;

  ConnectionTransaction(this._conn);

  @override
  Stream<String> query(String sql) => _conn.query(sql);

  @override
  Future<T> transact<T>(Future<T> Function(Transaction tx) fn) async {
    final tx = ConnectionTransaction(_conn);
    try {
      return await fn(tx);
    } finally {
      tx._closed = true;
    }
  }
}

class FutureAdapter extends Adapter {
  final Future<Adapter> _adapter;

  FutureAdapter(this._adapter);

  @override
  Stream<String> query(String sql) async* {
    final adapter = await _adapter;
    yield* adapter.query(sql);
  }

  @override
  Future<T> transact<T>(Future<T> Function(Transaction tx) fn) async => (await _adapter).transact(fn);
}

class LoggingAdapter extends Adapter {
  final Adapter _adapter;
  final void Function(String message) _log;

  LoggingAdapter(this._adapter, this._log);

  @override
  Stream<String> query(String sql) async* {
    _log('query($sql)');
    yield* _adapter.query(sql);
  }

  @override
  Future<T> transact<T>(Future<T> Function(Transaction tx) fn) async {
    _log('transact()');
    return await _adapter.transact((tx) async {
      return await fn(LoggingTransaction(tx, _log));
    });
  }
}

class LoggingTransaction extends Transaction {
  final Transaction _tx;
  final void Function(String message) _log;

  LoggingTransaction(this._tx, this._log);

  @override
  Stream<String> query(String sql) async* {
    _log('tx.query($sql)');
    yield* _tx.query(sql);
  }

  @override
  Future<T> transact<T>(Future<T> Function(Transaction tx) fn) async {
    _log('tx.transact()');
    return await _tx.transact((sp) async {
      return await fn(LoggingTransaction(sp, _log));
    });
  }
}

class ClosingAdapter extends Adapter {
  final Adapter _adapter;
  final Future<void> Function() _onClose;

  ClosingAdapter(this._adapter, this._onClose);

  @override
  Stream<String> query(String sql) => _adapter.query(sql);

  @override
  Future<T> transact<T>(Future<T> Function(Transaction tx) fn) => _adapter.transact(fn);
}

Adapter wrapped() => LoggingAdapter(ClosingAdapter(FutureAdapter(Future.value(Connection())), () async {}), (m) {});

// a function that ends in F has a flow, one that ends in C has none
void manyF() {
  wrapped().queryMany('select ', [source()]);
}

void manySqlF() {
  wrapped().queryMany(source(), ['x']);
}

void transactF() async {
  final v = source();
  await wrapped().transact((tx) async {
    await tx.transact((sp) async {
      sp.query(v);
    });
  });
}

void transactC() async {
  final v = source();
  await wrapped().transact((tx) async {
    sink('clean');
  });
}
