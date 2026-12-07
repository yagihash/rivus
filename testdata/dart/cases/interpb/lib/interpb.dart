import 'lib.dart';

// What the `toString` of an interpolated value returns is part of the string (the B direction of an implicit call): a function that
// ends in Y has a finding, one that ends in N has none.

class Src {
  @override
  String toString() => source();
}

class Clean {
  @override
  String toString() => 'clean';
}

void returnedY() {
  sink('x ${Src()}');
}

void returnedN() {
  sink('x ${Clean()}');
}

class Holder {
  Holder(this.v);
  final String v;
  @override
  String toString() => v;
}

void heldY() {
  sink('x ${Holder(source())}');
}
