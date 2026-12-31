// A value given to a function of the Dart SDK may be carried by the exception it throws. The functions whose names end in N
// have a note; those that end in C have none.

import 'dart:async';
import 'dart:convert';
import 'dart:io';

String source() => 'x';
void sink(Object? x) {}

// reads the content of the exception
void sourceN() {
  final v = source();
  try {
    int.parse(v);
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void printedN() {
  final v = source();
  try {
    Uri.parse(v);
  } catch (e) {
    sink('$e');
  }
}

void messageN() {
  final v = source();
  try {
    jsonDecode(v);
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void toStringN() {
  final v = source();
  try {
    DateTime.parse(v);
  } catch (e) {
    sink(e.toString());
  }
}

Future<void> futureN() async {
  final v = source();
  try {
    await Future<String>.error(v);
  } on Object catch (e) {
    sink(e as String);
  }
}

void wrappedN() {
  final v = source();
  try {
    int.parse(v);
  } catch (e) {
    throw StateError('bad: $e');
  }
}

void returnedN() => sink(returnsException(source()));
Object? returnsException(String s) {
  try {
    int.parse(s);
  } catch (e) {
    return e;
  }
  return null;
}

void rethrownToReaderN() {
  final v = source();
  try {
    try {
      int.parse(v);
    } catch (e) {
      rethrow;
    }
  } catch (e) {
    sink(e);
  }
}

void typeNotTakenN() {
  final v = source();
  try {
    try {
      int.parse(v);
    } on StateError catch (_) {}
  } catch (e) {
    sink(e);
  }
}

void throughFinallyN() {
  final v = source();
  try {
    try {
      int.parse(v);
    } finally {
      sink('done');
    }
  } catch (e) {
    sink(e);
  }
}

void capturedN() {
  final v = source();
  try {
    int.parse(v);
  } catch (e) {
    final show = () => sink(e);
    show();
  }
}

void encodesN() {
  final Object v = source();
  try {
    jsonEncode(v);
  } catch (e) {
    sink(e);
  }
}

// does not read the exception, or gives nothing that it could carry
int? unreadC() {
  final v = source();
  try {
    return int.parse(v);
  } catch (e) {
    return null;
  }
}

void noNameC() {
  final v = source();
  try {
    int.parse(v);
  } on FormatException {
    sink('bad');
  }
}

void rethrowC() {
  final v = source();
  try {
    int.parse(v);
  } catch (e) {
    rethrow;
  }
}

void throwAgainC() {
  final v = source();
  try {
    int.parse(v);
  } catch (e) {
    throw e;
  }
}

void testedC() {
  final v = source();
  try {
    int.parse(v);
  } catch (e) {
    if (e is FormatException) sink('format');
  }
}

void testedNotC() {
  final v = source();
  try {
    int.parse(v);
  } catch (e) {
    if (e is! FormatException) rethrow;
  }
}

class Mine {
  void take(String s) {}
}

// a method of the project, by its name: its body is read
void dynamicOwnC() {
  final v = source();
  final dynamic d = Mine();
  try {
    d.take(v);
  } catch (e) {
    sink(e);
  }
}

// the receiver may be a value of the SDK
void dynamicParamN(dynamic d) {
  final v = source();
  try {
    d.take(v);
  } catch (e) {
    sink(e);
  }
}

void tryParseC() {
  final v = source();
  try {
    int.tryParse(v);
  } catch (e) {
    sink(e);
  }
}

void printC() {
  final v = source();
  try {
    print(v);
  } catch (e) {
    sink(e);
  }
}

void encodesStringC() {
  final v = source();
  try {
    jsonEncode(v);
  } catch (e) {
    sink(e);
  }
}

void keptC() {
  final v = source();
  final list = <String>[];
  try {
    list.add(v);
    list.contains(v);
    stdout.writeln(v);
  } catch (e) {
    sink(e);
  }
}

void constantC() {
  source();
  try {
    int.parse('12');
  } catch (e) {
    sink(e);
  }
}

void outsideTryC() {
  final v = source();
  int.parse(v);
}

void ownFunctionC() {
  final v = source();
  try {
    mine(v);
  } catch (e) {
    sink(e);
  }
}

void mine(String s) {
  if (s.isEmpty) throw s;
}
