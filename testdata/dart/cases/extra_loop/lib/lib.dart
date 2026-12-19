String source() => 'x';
void sink(Object o) {}

class Req {
  final String path;
  Req(this.path);
}

class Resp {
  final int status;
  Resp(this.status);
}

abstract class Out {
  void log(String line);
}

class Store {
  final List<String> rows = [];

  void add(String line) {
    rows.add(line);
  }
}

class Effects implements Out {
  final Store fs = Store();

  @override
  void log(String line) {
    fs.add(line);
    sink(line);
  }
}

typedef Handler = Resp Function(Req r);
typedef Middleware = Handler Function(Handler next);

// Each layer calls the handler it wraps and then logs.
Middleware layerA(Out out) {
  Handler wrap(Handler next) {
    Resp run(Req r) {
      final resp = next(r); // call:a
      out.log('${r.path} ${resp.status}');
      return resp;
    }

    return run;
  }

  return wrap;
}

Middleware layerB(Out out) {
  Handler wrap(Handler next) {
    Resp run(Req r) {
      final resp = next(r); // call:b
      out.log('${r.path} ${resp.status}');
      return resp;
    }

    return run;
  }

  return wrap;
}

Resp leaf(Req r) {
  return Resp(200);
}

// The first of the middleware is the outermost: A wraps B wraps leaf.
Handler chain(Handler h, List<Middleware> ms) {
  for (var i = ms.length - 1; i >= 0; i--) {
    h = ms[i](h);
  }
  return h;
}

Resp handle(Handler h, Req r) {
  return h(r);
}

void main() {
  final e = Effects();
  final h = chain(leaf, [layerA(e), layerB(e)]);
  final resp = handle(h, Req(source()));
  e.log('${resp.status}');
}
