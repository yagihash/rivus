// A record or an object that goes through a function that returns its parameter, and a field of the result is read. A function
// whose name ends in N has the finding (the field that holds the source is read), one that ends in C has no finding (another
// field is read). The C functions that are in knownFalse of the test have a finding today: a false positive, because the path of the
// field is lost where the summary of the function is applied. (cmd/rivus/dart_recpath_test.go)
import 'lib.dart';

typedef Rec = ({String name, String tag});

Rec idr(Rec r) => r;

class Mut {
  String name = '';
  String tag = '';
}

Mut idm(Mut m) => m;

// no function in between
void directOtherC() {
  final r = (name: source(), tag: 'b');
  sink(r.tag);
}

void recNameN() {
  final r = idr((name: source(), tag: 'b'));
  sink(r.name);
}

void recOtherC() {
  final r = idr((name: source(), tag: 'b'));
  sink(r.tag);
}

void mutNameN() {
  final m = Mut();
  m.name = source();
  sink(idm(m).name);
}

void mutOtherC() {
  final m = Mut();
  m.name = source();
  sink(idm(m).tag);
}

// the record is made in the function and returned: the path is kept
Rec makeRec() => (name: source(), tag: 'b');

void madeOtherC() {
  sink(makeRec().tag);
}

void madeNameN() {
  sink(makeRec().name);
}
