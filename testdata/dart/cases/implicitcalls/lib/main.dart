// Calls that the source makes without writing them (G12): what rivus has at each of them is the edge or the uncertainty that
// cmd/rivus/dart_implicit_calls_test.go looks for, by the text of the line.

// the constructor that a class has by default calls the one of its superclass
class Base {}

mixin M on Base {}

class Mid extends Base {}

class Top extends Mid with M {}

class Alias = Base with M;

// `'$t'` calls t.toString()
class Tag {
  @override
  String toString() => 'tag';
}

String interpolated(Tag t) => 'is $t';

// a relational pattern calls the operator of the value, and a constant pattern the `==` of the constant
class Num {
  const Num(this.v);
  final int v;
  bool operator <(Num o) => v < o.v;
  @override
  bool operator ==(Object o) => o is Num && o.v == v;
  @override
  int get hashCode => v;
}

String matched(Num n) {
  switch (n) {
    case const Num(5):
      return 'five';
    case < const Num(3):
      return 'small';
    default:
      return 'other';
  }
}

// a call of a redirecting factory is a call of the constructor it redirects to
class Dot {
  Dot(this.n);
  factory Dot.one() = Dot._;
  Dot._(this.n);
  final int n;
}

Dot made() => Dot.one();

// reading a variable of the library runs its initializer, and a loop over an Iterable runs the body of a sync* function
int compute() => 1;

int lazy = compute();

int readLazy() => lazy;

Iterable<int> gen() sync* {
  yield 1;
}

int total() {
  var s = 0;
  for (final x in gen()) {
    s += x;
  }
  return s;
}
