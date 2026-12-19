String source() => 'x';
void sink(Object o) {}

abstract class Plugin {
  void send(String s);
}

class Effects {
  void out(String s) {
    sink(s);
  }
}

class Net implements Plugin {
  final Effects e;
  Net(this.e);

  @override
  void send(String s) {
    e.out(s);
  }
}

class Quiet implements Plugin {
  @override
  void send(String s) {}
}

typedef Factory = Plugin Function(String cfg);

class Entry {
  final String name;
  final Factory build;
  Entry(this.name, this.build);
}

// The factories are in a list; the one for an unknown name is in a field.
class Registry {
  final List<Entry> entries = [];
  late Factory fallback;

  void register(String name, Factory f) {
    entries.add(Entry(name, f));
  }

  void setDefault(Factory f) {
    fallback = f;
  }

  Plugin open(String name, String cfg) {
    for (final e in entries) {
      if (e.name == name) {
        return e.build(cfg); // call:build
      }
    }
    return fallback(cfg); // call:fallback
  }
}

class Makers {
  final Effects e;
  Makers(this.e);

  Plugin net(String cfg) {
    return Net(e);
  }

  Plugin quiet(String cfg) {
    return Quiet();
  }
}

void main() {
  final e = Effects();
  final m = Makers(e);
  final r = Registry();
  r.register('net', m.net);
  r.setDefault(m.quiet);
  r.open('net', 'c').send(source());
}
