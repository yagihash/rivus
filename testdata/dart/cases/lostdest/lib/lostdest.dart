// Writes whose destination the analysis cannot tell, or only in part, in Dart: each has the finding (// @found on the line
// of the source) or a note (// @note on the line of the write). (cmd/rivus/dart_lostdest_test.go)
import 'dart:async';
import 'lib.dart';

class Box {
  String v = '';
}

class Holder<T> {
  T item;
  Holder(this.item);
}

class Keep {
  static Box? shared;
}

Box? top;

void staticVar() {
  final o = Box();
  Keep.shared = o;
  Keep.shared!.v = source(); // @note
  sink(o.v);
}

void topVar() {
  final o = Box();
  top = o;
  top!.v = source(); // @note
  sink(o.v);
}

void writeGeneric<T>(Holder<T> h, String s) {
  final x = h.item;
  if (x is Box) {
    x.v = s; // @note
  }
}

void generic() {
  final o = Box();
  writeGeneric(Holder(o), source());
  sink(o.v);
}

class Owner {
  final StreamController<String> c = StreamController<String>();
  StreamSink<String> get out => c.sink;
}

void sinkVar() {
  final c = StreamController<String>();
  c.stream.listen((e) {
    sink(e);
  });
  final StreamSink<String> s = c.sink;
  s.add(source()); // @note
}

void sinkGetter() {
  final o = Owner();
  o.c.stream.listen((e) {
    sink(e);
  });
  o.out.add(source()); // @note
}

void controllerList() {
  final c = StreamController<String>();
  c.stream.listen((e) {
    sink(e);
  });
  final cs = <StreamController<String>>[c];
  cs[0].add(source()); // @note
}

// What is followed, and is not noted.
void direct() {
  final c = StreamController<String>();
  c.stream.listen((e) {
    sink(e);
  });
  c.add(source()); // @found
}

void directSink() {
  final c = StreamController<String>();
  c.stream.listen((e) {
    sink(e);
  });
  c.sink.add(source()); // @found
}

void listBox() {
  final o = Box();
  final xs = <Box>[o];
  xs[0].v = source(); // @found
  sink(o.v);
}

void fieldController() {
  final o = Owner();
  o.c.stream.listen((e) {
    sink(e);
  });
  o.c.add(source()); // @found
}

void paramSink(StreamSink<String> s) {
  s.add(source()); // @found
}

void passedSink() {
  final c = StreamController<String>();
  c.stream.listen((e) {
    sink(e);
  });
  paramSink(c.sink);
}

// a constant written to a static is not noted
void constantStatic() {
  Keep.shared!.v = 'constant';
}
