// An object given to unread code inside a list, whose type does not tell what it holds. A program of its own: what unread code is given here may hold an object of any class,
// which opens all of them. (cmd/rivus/dart_fieldbranch_test.go)
import 'package:fieldbranch_erased/lib.dart';

class Listed {
  bool l = false;
}

external void fillAll(List<Listed> all);

void listedRun(Listed o, String s) {
  if (o.l) sink(s);
}

void listedF() {
  final o = Listed();
  final all = <Listed>[];
  all.add(o);
  fillAll(all);
  listedRun(o, source());
}

void main() {
  listedF();
}
