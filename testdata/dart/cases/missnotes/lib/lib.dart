// The shapes whose flow rivus does not follow and says so in a note (internal/taint/dartnotes.go). A function or a closure
// of one whose name ends in N has a note, one that ends in C has none.
import 'dart:async';

String source() => 'x';
void sink(Object? x) {}

String firstN(dynamic l) => l.first;
String lastN(dynamic l) => l.last;
String singleN(dynamic l) => l.single;
int lengthC(dynamic l) => l.length;
String typedC(List<String> l) => l.first;

void handsListN() => sink(firstN([source(), 'a']));
void handsTypedC() => sink(typedC([source(), 'a']));
void handsLengthC() => sink(lengthC([source(), 'a']));

Future<void> lateN() async {
  var s = 'a';
  final gate = Completer<void>();
  final done = () async {
    await gate.future;
    sink(s);
  }();
  s = source();
  gate.complete();
  await done;
}

Future<void> otherVariableC() async {
  var s = 'a';
  var y = 'a';
  final gate = Completer<void>();
  final done = () async {
    await gate.future;
    sink(s);
  }();
  y = source();
  gate.complete();
  await done;
  sink(y);
}

Future<void> readBeforeAwaitC() async {
  var s = 'a';
  final gate = Completer<void>();
  final done = () async {
    sink(s);
    await gate.future;
  }();
  s = source();
  gate.complete();
  await done;
}

Future<void> assignedBeforeC() async {
  var s = 'a';
  final gate = Completer<void>();
  s = source();
  final done = () async {
    await gate.future;
    sink(s);
  }();
  gate.complete();
  await done;
}

// the closure reads after a call that it does not await: it runs to its end where it is called
void notAwaitedC() {
  var s = 'a';
  final done = () {
    sink('a');
    sink(s);
  };
  done();
  s = source();
}

class Obj {
  String a;
  Obj(this.a);
}

class Holder {
  Obj? o;
  String? name;
}

void Function(Holder) withObjectN(Obj o) => (h) {
      h.o = o;
    };

void Function(Holder) withStringC(String name) => (h) {
      h.name = name;
    };

void holds() {
  final h = Holder();
  withObjectN(Obj('a'))(h);
  withStringC(source())(h);
  sink(h.name);
}
