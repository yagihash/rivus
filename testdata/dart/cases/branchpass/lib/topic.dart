// A constant that decides a branch is given through functions that only pass it on. The source is given to one side of the
// branch: a function whose name ends in F has a flow, one that ends in C has none.
import 'lib.dart';

class Index {
  final String stem;
  final String low;
  Index(this.stem, this.low);
  String terms(String f) {
    var a = stem;
    switch (f) {
      case 'tags':
        a = low;
    }
    return a;
  }
}

abstract class Out {
  void put(String v);
}

class Sinking implements Out {
  @override
  void put(String v) => sink(v);
}

void suggest(Index x, Out o, String f) => o.put(x.terms(f));

void suggest2(Index x, Out o, String f) {
  final g = f;
  suggest(x, o, g);
}

String relay(Index x, String f) => x.terms(f);
String relay2(Index x, String f) => relay(x, f);

void otherArmC() {
  suggest2(Index('k', source()), Sinking(), 'terms');
}

void twoCallsAwayC() {
  sink(relay2(Index('k', source()), 'terms'));
}

void sameSideF() {
  sink(relay2(Index(source(), 'k'), 'terms'));
}

void otherConstF() {
  sink(relay2(Index('k', source()), 'tags'));
}

void twoConstantsF() {
  final x = Index('k', source());
  relay(x, 'terms');
  sink(relay(x, 'tags'));
}

String mode = '';

void runtimeF() {
  sink(relay2(Index('k', source()), mode));
}

String changed(Index x, String f) => x.terms('$f$mode');

void changedF() {
  sink(changed(Index('k', source()), 'terms'));
}

String sometimes(Index x, String f) {
  if (mode != '') {
    f = 'tags';
  }
  return x.terms(f);
}

void sometimesChangedF() {
  sink(sometimes(Index('k', source()), 'terms'));
}

String byClosure(Index x, String f) {
  void set() {
    f = 'tags';
  }

  set();
  return x.terms(f);
}

void changedByClosureF() {
  sink(byClosure(Index('k', source()), 'terms'));
}

String both(Index x, String f) {
  if (f == 'low') {
    return x.low;
  }
  return relay(x, f);
}

void bothC() {
  sink(both(Index('k', source()), 'terms'));
}

void bothF() {
  sink(both(Index('k', source()), 'low'));
}

String apply(String Function(String) get) => get(mode);

void funcValueF() {
  final x = Index('k', source());
  sink(apply(x.terms));
}

String named(Index x, {required String field}) => x.terms(field);

void namedArgC() {
  sink(named(Index('k', source()), field: 'terms'));
}

void namedArgF() {
  sink(named(Index('k', source()), field: 'tags'));
}
