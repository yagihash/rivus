// A method that picks a field by the name it is given is analysed with the constant of a call, so the arms of other names
// write and read nothing. Each case has one source; a name that ends in F has a flow, one that ends in C has none.
// (cmd/rivus/dart_namedfield_test.go)
import 'lib.dart';

class M {
  String o = '';
  String m = '';

  void set(String n, String v) {
    switch (n) {
      case 'o':
        o = v;
      case 'm':
        m = v;
    }
  }

  void setIf(String n, String v) {
    if (n == 'o') {
      o = v;
    } else {
      m = v;
    }
  }

  void write(String n, String v) {
    final to = n == 'o' ? this.o = v : this.m = v;
    to.length;
  }
}

void switchOtherC() {
  final x = M();
  x.set('o', source());
  sink(x.m);
}

void switchSameF() {
  final x = M();
  x.set('o', source());
  sink(x.o);
}

void switchUnknownF(String n) {
  final x = M();
  x.set(n, source());
  sink(x.m);
}

void ifOtherC() {
  final x = M();
  x.setIf('o', source());
  sink(x.m);
}

void ifSameF() {
  final x = M();
  x.setIf('m', source());
  sink(x.m);
}

void ternaryOtherC() {
  final x = M();
  x.write('o', source());
  sink(x.m);
}

void ternarySameF() {
  final x = M();
  x.write('o', source());
  sink(x.o);
}

void main(List<String> args) {
  switchOtherC();
  switchSameF();
  switchUnknownF(args.first);
  ifOtherC();
  ifSameF();
  ternaryOtherC();
  ternarySameF();
}
