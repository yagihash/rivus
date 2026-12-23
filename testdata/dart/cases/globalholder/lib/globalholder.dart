// Objects of dart:async made by a factory and kept in a top-level variable or a static field: what is written to one is read
// from it, in the same function or in another one. A function that ends in N has the finding; one that ends in C writes one
// variable and reads another, and has none.
import 'dart:async';

import 'lib.dart';

final topNew = StreamController<String>();
final topNewWritten = StreamController<String>();
final topNewRead = StreamController<String>();
final topBroadcast = StreamController<String>.broadcast();
final topBroadcastWritten = StreamController<String>.broadcast();
final topBroadcastRead = StreamController<String>.broadcast();
final topCompleter = Completer<String>();
final topCompleterWritten = Completer<String>();
final topCompleterRead = Completer<String>();

class Holder {
  static final statNew = StreamController<String>();
  static final statNewWritten = StreamController<String>();
  static final statNewRead = StreamController<String>();
  static final statBroadcast = StreamController<String>.broadcast();
  static final statBroadcastWritten = StreamController<String>.broadcast();
  static final statBroadcastRead = StreamController<String>.broadcast();
  static final statCompleter = Completer<String>();
  static final statCompleterWritten = Completer<String>();
  static final statCompleterRead = Completer<String>();
}

void topNewN() {
  topNew.add(source());
  topNew.stream.listen((v) {
    sink(v);
  });
}

void topNewOtherC() {
  topNewWritten.add(source());
  topNewRead.stream.listen((v) {
    sink(v);
  });
}

void topBroadcastN() {
  topBroadcast.add(source());
  topBroadcast.stream.listen((v) {
    sink(v);
  });
}

void topBroadcastOtherC() {
  topBroadcastWritten.add(source());
  topBroadcastRead.stream.listen((v) {
    sink(v);
  });
}

void topCompleterN() {
  topCompleter.complete(source());
  topCompleter.future.then((v) {
    sink(v);
  });
}

void topCompleterOtherC() {
  topCompleterWritten.complete(source());
  topCompleterRead.future.then((v) {
    sink(v);
  });
}

void statNewN() {
  Holder.statNew.add(source());
  Holder.statNew.stream.listen((v) {
    sink(v);
  });
}

void statNewOtherC() {
  Holder.statNewWritten.add(source());
  Holder.statNewRead.stream.listen((v) {
    sink(v);
  });
}

void statBroadcastN() {
  Holder.statBroadcast.add(source());
  Holder.statBroadcast.stream.listen((v) {
    sink(v);
  });
}

void statBroadcastOtherC() {
  Holder.statBroadcastWritten.add(source());
  Holder.statBroadcastRead.stream.listen((v) {
    sink(v);
  });
}

void statCompleterN() {
  Holder.statCompleter.complete(source());
  Holder.statCompleter.future.then((v) {
    sink(v);
  });
}

void statCompleterOtherC() {
  Holder.statCompleterWritten.complete(source());
  Holder.statCompleterRead.future.then((v) {
    sink(v);
  });
}

// ---- the write and the read in two functions ----

final apart = StreamController<String>();

void apartWrite() {
  apart.add(source());
}

void apartReadN() {
  apart.stream.listen((v) {
    sink(v);
  });
}
