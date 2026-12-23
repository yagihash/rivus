// An object that goes from a list into a StreamController and is taken out of the stream by `await for` keeps its fields: the path of a
// field of the element (the element of a list, the stream's element, the dereference, the field) has to be the same in the summary of the
// function that makes the stream and in the one that reads it. A function whose name ends in F has a flow; one that ends in C has none.
import 'dart:async';

String source() => 'tainted';
void sink(String s) {}

class Ev {
  final String topic;
  final String other;
  Ev(this.topic, this.other);
}

class Out {
  void dead(Ev ev) {
    sink(ev.topic);
  }

  void deadOther(Ev ev) {
    sink(ev.other);
  }
}

void publish(StreamController<Ev> ctl, List<Ev> evs) {
  for (final ev in evs) {
    ctl.add(ev);
  }
  ctl.close();
}

Future<void> drain(Stream<Ev> s, Out o) async {
  await for (final ev in s) {
    o.dead(ev);
  }
}

Future<void> drainOther(Stream<Ev> s, Out o) async {
  await for (final ev in s) {
    o.deadOther(ev);
  }
}

Future<void> run(List<Ev> evs, Out o) async {
  final ctl = StreamController<Ev>();
  publish(ctl, evs);
  await drain(ctl.stream, o);
}

Future<void> runOther(List<Ev> evs, Out o) async {
  final ctl = StreamController<Ev>();
  publish(ctl, evs);
  await drainOther(ctl.stream, o);
}

Future<void> listStreamTopicF() async {
  await run([Ev(source(), '')], Out());
}

// the field that is read is not the one that holds the source
Future<void> listStreamTopicC() async {
  await run([Ev('', source())], Out());
}

Future<void> listStreamOtherF() async {
  await runOther([Ev('', source())], Out());
}

Future<void> listStreamOtherC() async {
  await runOther([Ev(source(), '')], Out());
}

// the same list, built in the function that starts the stream
Future<void> localStreamTopicF() async {
  final ctl = StreamController<Ev>();
  publish(ctl, [Ev(source(), '')]);
  await drain(ctl.stream, Out());
}

// the same through a list that the elements are added to
void drainList(List<Ev> s, Out o) {
  for (final ev in s) {
    o.dead(ev);
  }
}

void runList(List<Ev> evs, Out o) {
  final l = <Ev>[];
  for (final ev in evs) {
    l.add(ev);
  }
  drainList(l, o);
}

void listListTopicF() {
  runList([Ev(source(), '')], Out());
}

void listListTopicC() {
  runList([Ev('', source())], Out());
}

// the element is a container itself (a list of lists): the held path of the outer list's element is a whole list, not an object, and
// the read goes through the inner list's `[]` step too
void drainNested(List<List<Ev>> s, Out o) {
  for (final inner in s) {
    for (final ev in inner) {
      o.dead(ev);
    }
  }
}

void runNested(List<List<Ev>> lists, Out o) {
  final l = <List<Ev>>[];
  for (final inner in lists) {
    l.add(inner);
  }
  drainNested(l, o);
}

void nestedListTopicF() {
  runNested([
    [Ev(source(), '')]
  ], Out());
}

void nestedListTopicC() {
  runNested([
    [Ev('', source())]
  ], Out());
}

// the same through a stream of lists
Future<void> drainNestedStream(Stream<List<Ev>> s, Out o) async {
  await for (final inner in s) {
    for (final ev in inner) {
      o.dead(ev);
    }
  }
}

Future<void> runNestedStream(List<List<Ev>> lists, Out o) async {
  final ctl = StreamController<List<Ev>>();
  for (final inner in lists) {
    ctl.add(inner);
  }
  ctl.close();
  await drainNestedStream(ctl.stream, o);
}

Future<void> nestedStreamTopicF() async {
  await runNestedStream([
    [Ev(source(), '')]
  ], Out());
}

Future<void> nestedStreamTopicC() async {
  await runNestedStream([
    [Ev('', source())]
  ], Out());
}

// A sink that also stores what it gets under a constant key of a map. The key has a cell of its own, so the functions that
// see the store read their cells the other way (elemidx.go), which has to find the same flows.
final Map<String, String> lastSent = {};

void record(String s) {
  lastSent['last'] = s;
}

class Effects {
  final StreamController<String> dl = StreamController<String>(sync: true);
  Effects() {
    dl.stream.listen(writeDead);
  }

  void writeDead(String line) {
    sink(line);
    record(line);
  }

  void audit(Ev ev) {
    sink(ev.topic);
    record(ev.topic);
  }
}

class Bus {
  void Function(Ev)? one;
}

Future<void> drainBus(Bus b, Stream<Ev> s) async {
  await for (final ev in s) {
    b.one!(ev);
  }
}

Future<void> runBus(List<Ev> evs) async {
  final Effects e = Effects();
  final ctl = StreamController<Ev>(sync: true);
  final b = Bus();
  b.one = e.audit;
  final done = drainBus(b, ctl.stream);
  for (final ev in evs) {
    ctl.add(ev);
  }
  await done;
}

Future<void> constantKeyTopicF() async {
  await runBus([Ev(source(), '')]);
}

Future<void> constantKeyTopicC() async {
  await runBus([Ev('', source())]);
}
