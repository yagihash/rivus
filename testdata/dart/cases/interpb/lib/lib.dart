// The source and the sink of the fixture.
String source() => 'x';
void sink(Object? s) {}

class Reads {
  Reads(this.v);
  final String v;
  @override
  String toString() => v;
}

class Constant {
  Constant(this.v);
  final String v;
  @override
  String toString() => 'c';
}

Reads readsSource() => Reads('');
Constant constantSource() => Constant('');
