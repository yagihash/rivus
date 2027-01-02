// A field written through dart:mirrors. A program of its own: what unread code is given here may hold an object of any class,
// which opens all of them. (cmd/rivus/dart_fieldbranch_test.go)
import 'dart:mirrors';

import 'package:fieldbranch_mirrors/lib.dart';

class Mirrored {
  bool m = false;
}

void mirrorRun(Mirrored o, String s) {
  if (o.m) sink(s);
}

void mirrorF() {
  final o = Mirrored();
  reflect(o).setField(#m, true);
  mirrorRun(o, source());
}

void main() {
  mirrorF();
}
