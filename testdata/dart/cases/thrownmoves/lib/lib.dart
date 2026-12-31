// A model says that a function of the SDK puts what it is given in the exception it throws (`to: throw.source`,
// `to: throw`). The functions whose names end in N give their value to a sink; those that end in C do not.

import 'dart:async';

String source() => 'x';
void sink(Object? x) {}

// int.parse: throw.source (an extend of the built-in row)
void fieldN() {
  try {
    int.parse(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void otherFieldC() {
  try {
    int.parse(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void interpolatedN() {
  try {
    int.parse(source());
  } catch (e) {
    sink('$e');
  }
}

void toStringN() {
  try {
    int.parse(source());
  } catch (e) {
    sink(e.toString());
  }
}

void castN() {
  try {
    int.parse(source());
  } catch (e) {
    sink((e as FormatException).source);
  }
}

void parseIt(String s) {
  int.parse(s);
}

void callerN() {
  try {
    parseIt(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

// a clause of another type takes the exception as it does one thrown by a body that is read
void otherTypeN() {
  try {
    int.parse(source());
  } on StateError catch (e) {
    sink(e);
  }
}

Future<void> parseLater(String s) async {
  int.parse(s);
}

Future<void> awaitedN() async {
  try {
    await parseLater(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

// Uri.parse: throw (a row of the user that replaces the built-in one)
void wholeN() {
  try {
    Uri.parse(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

// a function with no model keeps the note
void unmodelledC() {
  try {
    Uri.decodeComponent(source());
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

// catchError: the same for the model and for a body that throws
void throws(String s) => throw FormatException('bad', s);

Future<void> bodyAsync(String s) async => throws(s);

void bodyCatchError() {
  bodyAsync(source()).catchError((Object e) => sink(e));
}

void modelCatchError() {
  parseLater(source()).catchError((Object e) => sink(e));
}
