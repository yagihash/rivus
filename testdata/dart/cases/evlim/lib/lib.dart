// The shape of the eventloop program of rivus-bench in which a limit that is read (`source()`) decides whether a handler is called,
// and the handler puts a count that no source has touched to the sink: an implicit flow (the value only decides whether the sink is
// reached). rivus does not model implicit flows. These are reported anyway, through the cut of an access path: the limit sits in
// the closure of the middleware (`.../h/cap:..`), which is stored in a list of routes below the depth limit, so the cut taints the
// whole closure `table/[]/*/h`; the call `r.h(ev)` of a tainted closure then taints the receiver of the handler that the list
// holds as well, and the handler's own count is read from it. Without the steps `*` and `[]` counting in the depth (freeElemSegs)
// the limit stays at `.../h/cap:../max` and none of them is reported.
//
// A function whose name ends in F has the flow and rivus reports it today; one that ends in C has none; one that ends in MissF has
// the flow and rivus does not report it. The test (cmd/rivus/dart_evlim_test.go) pins all of them, told by the function of the source.

int source() => 0;
void sink(int n) {}

class Event {
  final int n;
  Event(this.n);
}

typedef Handler = void Function(Event ev);
typedef Middleware = Handler Function(Handler next);

class Stats {
  int count = 0;
}

abstract class Out {
  void putNum(int n);
}

class Effects implements Out {
  final List<int> outbox = [];
  @override
  void putNum(int n) {
    outbox.add(n);
    sink(n);
  }
}

// the handler: it counts the events and puts the count to the output
class Adder {
  final Stats st;
  final Out out;
  Adder(this.st, this.out);
  void call(Event ev) {
    st.count++;
    out.putNum(st.count);
  }
}

// a middleware that stops the events with a number above the limit it captured
class Guard {
  final Handler next;
  final int max;
  Guard(this.next, this.max);
  void call(Event ev) {
    if (ev.n > max) {
      return;
    }
    next(ev);
  }
}

Middleware capAt(int max) {
  Handler wrap(Handler next) {
    return Guard(next, max).call;
  }

  return wrap;
}

Handler chain(Handler h, List<Middleware> ms) {
  for (var i = ms.length - 1; i >= 0; i--) {
    h = ms[i](h);
  }
  return h;
}

class Route {
  final String name;
  final Handler h;
  Route(this.name, this.h);
}

class Reset {
  final Stats st;
  Reset(this.st);
  void call(Event ev) {
    st.count = 0;
  }
}

void run(List<Route> table, List<Event> evs) {
  for (final ev in evs) {
    for (final r in table) {
      r.h(ev);
    }
  }
}

// the whole shape: a table of routes, the first one wrapped by a middleware that captured the limit
void limTableF() {
  final st = Stats();
  final out = Effects();
  final table = [
    Route('add', chain(Adder(st, out).call, [capAt(source())])),
    Route('reset', Reset(st).call),
  ];
  run(table, [Event(1), Event(2)]);
}

// the same, the limit is read and not used
void limTableC() {
  source();
  final st = Stats();
  final out = Effects();
  final table = [
    Route('add', chain(Adder(st, out).call, [capAt(5)])),
    Route('reset', Reset(st).call),
  ];
  run(table, [Event(1), Event(2)]);
}

// the guarded handler is called straight, with no table
void limDirectMissF() {
  final st = Stats();
  final out = Effects();
  final h = chain(Adder(st, out).call, [capAt(source())]);
  h(Event(1));
}

// the middleware is applied by hand, with no chain
void limTableNoChainF() {
  final st = Stats();
  final out = Effects();
  final table = [
    Route('add', capAt(source())(Adder(st, out).call)),
    Route('reset', Reset(st).call),
  ];
  run(table, [Event(1), Event(2)]);
}

// one route only: the list has no other element to smear the value on
void limTableOneF() {
  final st = Stats();
  final out = Effects();
  final table = [Route('add', chain(Adder(st, out).call, [capAt(source())]))];
  run(table, [Event(1), Event(2)]);
}

// the Guard is made in the caller, its `call` is the handler
void limTableGuardF() {
  final st = Stats();
  final out = Effects();
  final table = [
    Route('add', Guard(Adder(st, out).call, source()).call),
    Route('reset', Reset(st).call),
  ];
  run(table, [Event(1), Event(2)]);
}

// the handler is taken out of the list by index
void runAt(List<Route> table, Event ev) {
  table[0].h(ev);
}

void limTableIndexF() {
  final st = Stats();
  final out = Effects();
  final table = [
    Route('add', chain(Adder(st, out).call, [capAt(source())])),
    Route('reset', Reset(st).call),
  ];
  runAt(table, Event(1));
}
