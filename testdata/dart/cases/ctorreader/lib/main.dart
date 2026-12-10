import 'dart:async';

// A constructor that starts a listener on a stream of the object it builds; what the listener is given is added later, by whoever
// got the object. The sink is in the listener, and the flow is the caller's.
String source() => 'x';
void sink(Object? o) {}

class Bus {
  final StreamController<String> ch = StreamController<String>(sync: true);

  Bus() {
    final Stream<String> lines = ch.stream;
    lines.listen(read);
  }

  void read(String s) {
    sink(s); // the sink of the cell that a later caller fills
  }

  void put(String s) {
    ch.add(s);
  }
}

void fed() {
  final b = Bus();
  b.put(source());
}

void idle() {
  final b = Bus();
  b.put('const');
}
