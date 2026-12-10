// A constructor that starts a reader of a collection of the object it builds (a callback that is run over the elements the
// collection holds); what the callback is given is added later, by whoever got the object. The sink is in the callback, and the
// flow is the caller's.
String source() => 'x';
void sink(Object? o) {}

class Bus {
  final List<String> items = [];

  Bus() {
    items.forEach(read);
  }

  void read(String s) {
    sink(s); // the sink of the cell that a later caller fills
  }

  void put(String s) {
    items.add(s);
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
