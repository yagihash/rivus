// The project's own iterator gives the value it was made with: what its body does is followed beside what is guessed of the
// SDK's implementations.
String source() => '';
void sink(String s) {}

class Echo implements Iterator<String> {
  final String v;
  Echo(this.v);
  String get current => v;
  bool moveNext() => true;
}

class EchoItems extends Iterable<String> {
  final String v;
  EchoItems(this.v);
  Iterator<String> get iterator => Echo(v);
}

void ownEcho() {
  for (final n in EchoItems(source())) {
    sink(n);
  }
}
