String source() => 'x';
void sink(Object o) {}

class Store {
  final List<String> rows = [];

  void add(String line) {
    rows.add(line);
  }
}

class Effects {
  final Store fs = Store();

  void log(String line) {
    fs.add(line);
    sink(line);
  }
}

typedef Handler = void Function(String s);

class Guard {
  final Handler next;
  final Effects out;
  Guard(this.next, this.out);

  void call(String s) {
    out.log(s);
    next(s); // call:guard
  }
}

void toSink(String s) {
  sink(s);
}

void toNothing(String s) {}

// One allocation site makes every Guard.
Handler guarded(Handler h, Effects out) => Guard(h, out).call;

void run(Handler h, String s) {
  h(s);
}

void main() {
  final e = Effects();
  final live = guarded(toSink, e);
  guarded(toNothing, e); // made, never called
  run(live, source());
}
