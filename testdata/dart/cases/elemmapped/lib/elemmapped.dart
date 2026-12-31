// What the function given to `map` or `generate` returns is an element of the result, not the result itself, and a copy of
// a list that is a parameter or a field keeps the fields of its elements apart: a function whose name ends in F has a
// finding, one that ends in C has none. (cmd/rivus/dart_elemread_test.go)
import 'dart:convert';

import 'lib.dart';

class R {
  String a, b;
  R(this.a, this.b);
  R.one(this.a) : b = 'x';
}

R made() => R(source(), 'x');
R head(Iterable<R> l) => l.first;
List<R> copied(Iterable<R> l) => List.of(l);

class Svc {
  final List<R> items;
  Svc(this.items);
  List<R> all() => List.of(items);
}

Iterable<R> lazy() => ['k'].map((k) => made());

class Held {
  late Iterable<R> items = ['k'].map((k) => made());
}

void forMapF() {
  for (final e in ['k'].map((k) => R(source(), k))) {
    sink(e.a);
  }
}

void forMapC() {
  for (final e in ['k'].map((k) => R(source(), k))) {
    sink(e.b);
  }
}

void listMapF() {
  final List<String> l = ['k'];
  for (final e in l.map((k) => made())) {
    sink(e.a);
  }
}

void returnedF() {
  for (final e in lazy()) {
    sink(e.a);
  }
}

void returnedC() {
  for (final e in lazy()) {
    sink(e.b);
  }
}

void fieldF() {
  for (final e in Held().items) {
    sink(e.a);
  }
}

void spreadF() {
  for (final e in [...['k'].map((k) => made())]) {
    sink(e.a);
  }
}

void indexF() {
  sink(['k'].map((k) => made()).toList()[0].a);
}

void indexC() {
  sink(['k'].map((k) => made()).toList()[0].b);
}

void whereF() {
  for (final e in ['k'].map((k) => made()).where((e) => true)) {
    sink(e.a);
  }
}

void joinF() {
  sink(['k'].map((k) => source()).join());
}

void wholeF() {
  sink(['k'].map((k) => made()));
}

void tearOffF() {
  for (final e in [source()].map(R.one)) {
    sink(e.a);
  }
}

void tearOffC() {
  for (final e in [source()].map(R.one)) {
    sink(e.b);
  }
}

void generateF() {
  for (final e in List.generate(1, (i) => made())) {
    sink(e.a);
  }
}

void generateC() {
  for (final e in List.generate(1, (i) => made())) {
    sink(e.b);
  }
}

void generateTextF() {
  sink(List.generate(1, (i) => source()).join());
}

void iterableGenerateF() {
  for (final e in Iterable.generate(1, (i) => made())) {
    sink(e.a);
  }
}

void iterableGenerateC() {
  for (final e in Iterable.generate(1, (i) => made())) {
    sink(e.b);
  }
}

void helperF() {
  sink(head([R(source(), 'x')]).a);
}

void helperC() {
  sink(head([R(source(), 'x')]).b);
}

void helperMapF() {
  sink(head(['k'].map((k) => R(source(), k)).toList()).a);
}

void helperTaintedF() {
  sink(head(jsonDecode(source()) as List<R>).b);
}

void helperCopyF() {
  sink(copied([made()]).first.a);
}

void helperCopyC() {
  sink(copied([made()]).first.b);
}

void methodF() {
  for (final e in Svc([made()]).all()) {
    sink(e.a);
  }
}

void methodC() {
  for (final e in Svc([made()]).all()) {
    sink(e.b);
  }
}

void helperKeysF() {
  sink(head({made(): 1}.keys).a);
}

void helperFilledF() {
  sink(head(List<R>.filled(1, made())).a);
}

void splitF() {
  sink(source().split(',').map((e) => e).join());
}
