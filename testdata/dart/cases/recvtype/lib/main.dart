// The candidates of a call of an instance member are made from the class that the static type of the receiver names
// (`ma` is an MA), not from the class that declares the member (the mixin A, which AB applies too, and B's members
// override A's there): a getter, a setter, an operator, an index and a section of a cascade, as a method; and where the
// source writes no receiver: a relational pattern (the matched value) and a field of an object pattern (its type).
// `o == eq` of an Object `o` is a call of the `==` that a class of the program overrides it with.

class Base {}

class Mid extends Base {}

mixin A on Base {
  String who() => 'A';
  String get name => 'A';
  set name(String v) {}
  String operator +(String o) => 'A';
  String operator -() => 'A';
  String operator [](int i) => 'A';
  bool operator <(int i) => true;
}

mixin B on Base {
  String who() => 'B';
  String get name => 'B';
  set name(String v) {}
  String operator +(String o) => 'B';
  String operator -() => 'B';
  String operator [](int i) => 'B';
  bool operator <(int i) => true;
}

class MA = Mid with A;

class AB = Base with A, B;

class Eq {
  @override
  bool operator ==(Object o) => true;
  @override
  int get hashCode => 0;
}

void main() {
  final ma = MA();
  final ab = AB();
  ma.who(); // c_method
  ma.name; // c_getter
  ma.name = 'x'; // c_setter
  ma + 'x'; // c_plus
  -ma; // c_neg
  ma[0]; // c_index
  ma..who(); // c_cascade
  ab.who(); // c_other
  if (ma case < 1) {} // c_relational
  if (ma case MA(name: 'x')) {} // c_objfield
  Object o = ma;
  o == Eq(); // c_objeq
  // A tear-off is one function for the method, shared by every tear-off: it calls every implementation, whatever the
  // receiver of the first tear-off was (an A that is an AB reaches B.who).
  A x = ab;
  final f = ma.who;
  final g = x.who;
  f();
  g();
}
