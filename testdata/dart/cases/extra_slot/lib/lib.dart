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
typedef Middleware = Handler Function(Handler next);
typedef Check = bool Function(String s);

bool allow(String s) => true;

bool deny(String s) => false;

Check pick(bool ok) {
  if (ok) {
    return allow;
  }
  return deny;
}

// A layer that captures a check (a function), beside the handler it wraps.
Middleware gate(Check check, Effects out) {
  Handler wrap(Handler next) {
    void run(String s) {
      if (!check(s)) { // call:check
        out.log(s);
        return;
      }
      next(s);
    }

    return run;
  }

  return wrap;
}

Middleware plain(Effects out) {
  Handler wrap(Handler next) {
    void run(String s) {
      out.log(s);
      next(s);
    }

    return run;
  }

  return wrap;
}

void leaf(String s) {
  sink(s);
}

Handler chain(Handler h, List<Middleware> ms) {
  for (var i = ms.length - 1; i >= 0; i--) {
    h = ms[i](h);
  }
  return h;
}

void handle(Handler h, String s) {
  h(s);
}

void serve(bool ok) {
  final e = Effects();
  final h = chain(leaf, [gate(pick(ok), e), plain(e)]);
  handle(h, source());
}

void main() {
  serve(true);
  serve(false);
}
