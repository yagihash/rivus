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
    Uri.decodeComponent(v);
  } on ArgumentError catch (e) {
    sink(e.invalidValue);
  }
}

void printedN() {
  final v = source();
  try {
    Uri.decodeFull(v);
  } catch (e) {
    sink('$e');
  }
}

void messageN() {
  final v = source();
  try {
    Uri.decodeQueryComponent(v);
  } on ArgumentError catch (e) {
    sink(e.message);
  }
}

void toStringN() {
  final v = source();
  try {
    RegExp(v);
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
    Uri.decodeComponent(v);
  } catch (e) {
    throw StateError('bad: $e');
  }
}

void returnedN() => sink(returnsException(source()));
Object? returnsException(String s) {
  try {
    Uri.decodeComponent(s);
  } catch (e) {
    return e;
  }
  return null;
}

void rethrownToReaderN() {
  final v = source();
  try {
    try {
      Uri.decodeComponent(v);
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
      Uri.decodeComponent(v);
    } on StateError catch (_) {}
  } catch (e) {
    sink(e);
  }
}

void throughFinallyN() {
  final v = source();
  try {
    try {
      Uri.decodeComponent(v);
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
    Uri.decodeComponent(v);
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
String? unreadC() {
  final v = source();
  try {
    return Uri.decodeComponent(v);
  } catch (e) {
    return null;
  }
}

void noNameC() {
  final v = source();
  try {
    Uri.decodeComponent(v);
  } on ArgumentError {
    sink('bad');
  }
}

void rethrowC() {
  final v = source();
  try {
    Uri.decodeComponent(v);
  } catch (e) {
    rethrow;
  }
}

void throwAgainC() {
  final v = source();
  try {
    Uri.decodeComponent(v);
  } catch (e) {
    throw e;
  }
}

void testedC() {
  final v = source();
  try {
    Uri.decodeComponent(v);
  } catch (e) {
    if (e is ArgumentError) sink('argument');
  }
}

void testedNotC() {
  final v = source();
  try {
    Uri.decodeComponent(v);
  } catch (e) {
    if (e is! ArgumentError) rethrow;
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
    Uri.decodeComponent('12');
  } catch (e) {
    sink(e);
  }
}

void outsideTryC() {
  final v = source();
  Uri.decodeComponent(v);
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

// The row of a decoder of JSON speaks for what the SDK throws, not for what a reviver throws.
Object? revive(Object? key, Object? value) => throw FormatException('bad value $value');

void reviverN() {
  try {
    jsonDecode(source(), reviver: revive);
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void codecReviverN() {
  try {
    json.decode(source(), reviver: revive);
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void unknownReviverN(dynamic reviver) {
  try {
    jsonDecode(source(), reviver: reviver);
  } on FormatException catch (e) {
    sink(e.message);
  }
}

// the codec may hold a reviver
void heldCodecN(JsonCodec codec) {
  try {
    codec.decode(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

// a row of the user (rules.rules.yaml) for a function that is given a function
void callbackRowN() {
  try {
    'a'.replaceAllMapped(source(), (m) => throw FormatException('bad'));
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void nullReviverC() {
  try {
    jsonDecode(source(), reviver: null);
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void jsonConstantC() {
  try {
    json.decode(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}
