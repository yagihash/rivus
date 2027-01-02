// A pattern that may fail to match leaves the values as they were: in a function that ends in F the value of the source that the
// body of the case overwrites still reaches the sink where the pattern does not match; in one that ends in C the pattern always
// matches (or the switch is exhaustive), and the value is overwritten on every path.
import 'lib.dart';

class Leaf {
  Object? b = '';
}

sealed class Shape {}

class Circle extends Shape {}

class Square extends Shape {
  Square([this.held = '']);
  final String held;
  Object? get boom => throw held;
}

enum Color { red, green }

void varTypeF(Object? o) {
  var a = source();
  if (o case Leaf x) {
    a = 'c';
  }
  sink(a);
}

void wildcardTypeF(Object? o) {
  var a = source();
  if (o case Leaf _) a = 'c';
  sink(a);
}

void switchTypeF(Object? o) {
  var a = source();
  switch (o) {
    case String x:
      a = 'c';
    case int x:
      break;
  }
  sink(a);
}

// `Object?` is no exhaustive type: the last case can fail too
void lastCaseOfObjectF(Object? o) {
  var a = source();
  switch (o) {
    case null:
      a = 'd';
    case int x:
      a = 'c';
  }
  sink(a);
}

void listF(List<int> l) {
  var a = source();
  if (l case [var x]) a = 'c';
  sink(a);
}

void listRestF(List<int> l) {
  var a = source();
  if (l case [var x, ...]) a = 'c';
  sink(a);
}

void listOfObjectF(Object? o) {
  var a = source();
  if (o case [...]) a = 'c';
  sink(a);
}

void mapF(Map<String, int> m) {
  var a = source();
  if (m case {'k': var v}) a = 'c';
  sink(a);
}

void recordOfObjectF(Object? o) {
  var a = source();
  if (o case (var x, var y)) a = 'c';
  sink(a);
}

void recordShapeF((int, int, int)? r) {
  var a = source();
  if (r case (var x, var y, var z)) a = 'c';
  sink(a);
}

void recordFieldF((Object?, int) r) {
  var a = source();
  if (r case (int x, var y)) a = 'c';
  sink(a);
}

void nestedListF((Object?, int) r) {
  var a = source();
  if (r case (var x, int y) && (Leaf _, var z)) a = 'c';
  sink(a);
}

void orF(Object? o) {
  var a = source();
  if (o case int _ || String _) a = 'c';
  sink(a);
}

// both sides of the `||` can fail, the left one into the right one: the `else` runs
void orElseF(Object? o) {
  var a = '';
  if (o case [_] || Leaf _) {
  } else {
    a = source();
  }
  sink(a);
}

void whenF(Object? o, bool b) {
  var a = source();
  if (o case Object? x when b) a = 'c';
  sink(a);
}

void switchExprF(Object? o) {
  var a = source();
  final _ = switch (o) {
    Leaf x => a = 'c',
    _ => '',
  };
  sink(a);
}

void elementF(Object? o) {
  var a = source();
  final _ = [if (o case Leaf x) a = 'c'];
  sink(a);
}

void notLastOfSealedF(Shape s) {
  var a = source();
  switch (s) {
    case Circle c:
      a = 'c';
    case Square q:
      break;
  }
  sink(a);
}

void subtypeC(Leaf o) {
  var a = source();
  if (o case Leaf x) a = 'c';
  sink(a);
}

void varC(Object? o) {
  var a = source();
  if (o case var x) a = 'c';
  sink(a);
}

void listRestC(List<int> l) {
  var a = source();
  if (l case [...var r]) a = 'c';
  sink(a);
}

void recordC((int, {String s}) r) {
  var a = source();
  if (r case (int x, s: var y)) a = 'c';
  sink(a);
}

void declarationC(dynamic d) {
  var a = source();
  try {
    final (x, y) = d;
    a = 'c';
  } catch (_) {}
  sink(a);
}

void assignmentC(dynamic d) {
  var a = source();
  var x, y;
  try {
    (x, y) = d;
    a = 'c';
  } catch (_) {}
  sink(a);
}

void sealedC(Shape s) {
  var a = source();
  switch (s) {
    case Circle c:
      a = 'c';
    case Square q:
      a = 'd';
  }
  sink(a);
}

void sealedRecordC(Shape s, Shape t) {
  var a = source();
  switch ((s, t)) {
    case (Circle x, Shape y):
      a = 'c';
    case (Square x, Shape y):
      a = 'd';
  }
  sink(a);
}

void enumC(Color c) {
  var a = source();
  switch (c) {
    case Color.red:
      a = 'c';
    case Color x:
      a = 'd';
  }
  sink(a);
}

void sealedExprC(Shape s) {
  var a = source();
  try {
    final _ = switch (s) {
      Circle c => a = 'c',
      Square q => a = 'd',
    };
  } catch (_) {}
  sink(a);
}

// the left side of an `||` fails into the right one also in the last case of an exhaustive switch: the getter of the right
// side is called
void lastOrF() {
  Shape s = Square(source());
  try {
    switch (s) {
      case Circle _ || Square(boom: _):
        break;
    }
  } catch (e) {
    sink(e);
  }
}

// the rest takes the whole list, and the pattern of the rest can fail
void listRestNestedF(List<int> l) {
  var a = source();
  if (l case [...[var x]]) a = 'c';
  sink(a);
}

void otherShapeF((int, int) r) {
  var a = source();
  if (r case (var x, var y, var z)) a = 'c';
  sink(a);
}

// a type that does not resolve says nothing: the pattern may fail
void unresolvedTypeF(Object? o) {
  var a = source();
  if (o case Missing x) a = 'c';
  sink(a);
}

void unresolvedValueF(Missing m) {
  var a = source();
  if (m case Leaf x) a = 'c';
  sink(a);
}

void main() {
  Object? o;
  varTypeF(o);
  wildcardTypeF(o);
  switchTypeF(o);
  lastCaseOfObjectF(o);
  listF([]);
  listRestF([]);
  listOfObjectF(o);
  mapF({});
  recordOfObjectF(o);
  recordShapeF(null);
  recordFieldF((o, 1));
  nestedListF((o, 1));
  orF(o);
  orElseF(o);
  whenF(o, true);
  switchExprF(o);
  elementF(o);
  notLastOfSealedF(Circle());
  subtypeC(Leaf());
  varC(o);
  listRestC([]);
  recordC((1, s: ''));
  declarationC(o);
  assignmentC(o);
  sealedC(Circle());
  sealedRecordC(Circle(), Square());
  enumC(Color.red);
  sealedExprC(Circle());
  lastOrF();
  listRestNestedF([]);
  otherShapeF((1, 2));
  unresolvedTypeF(o);
  unresolvedValueF(o);
}
