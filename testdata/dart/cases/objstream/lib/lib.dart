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
