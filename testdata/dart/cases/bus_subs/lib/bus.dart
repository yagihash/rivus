// The shape of the subscribers of the eventbus programs of rivus-bench that the topic of an event does not tell apart: a bus that keeps
// (topic, subscriber) entries in one list and hands an event to the entries whose topic equals its own. Each case sends one event with
// a source in its text; the name is <source>To<sink>, and ends in F (the flow is real: it must stay) or X (the flow is not real and
// rivus still reports it: a known false positive; the change that removes it renames its case to C). (cmd/rivus/dart_bus_subs_test.go)
//
// Why the X cases are reported: every `Entry` is made at the one place in `subscribe`, so the topics of all the entries are one set
// ({order, login, note}) and their subscribers are one set, and the pair of an entry is lost: the topic of an event is never disjoint
// from that set, and `e.sub.handle(ev)` reaches every subscriber (noteToAuditX). The two `Func` hold their closure in the one field `f`,
// so a `Func` subscribed to notes calls the closures of the other (noteToMetricX).
import 'lib.dart';

class Event {
  final String topic;
  final String text;
  Event(this.topic, this.text);
}

abstract class Subscriber {
  void handle(Event ev);
}

typedef Fn = void Function(Event ev);

/// Makes a subscriber of a closure.
class Func implements Subscriber {
  final Fn f;
  Func(this.f);

  @override
  void handle(Event ev) {
    f(ev);
  }
}

class Entry {
  final String topic;
  final Subscriber sub;
  Entry(this.topic, this.sub);
}

class Bus {
  final List<Entry> subs = [];

  void subscribe(String topic, Subscriber s) {
    subs.add(Entry(topic, s));
  }

  void dispatch(Event ev) {
    for (final e in subs) {
      if (e.topic == ev.topic) {
        e.sub.handle(ev);
      }
    }
  }
}

/// What the subscribers write: one sink for each.
class Out {
  void audit(String text) {
    sinkAudit(text);
  }

  void metric(String line) {
    sinkMetric(line);
  }
}

/// Subscribes to orders and logins.
class Auditor implements Subscriber {
  final Out out;
  Auditor(this.out);

  @override
  void handle(Event ev) {
    out.audit(ev.text);
  }
}

/// Hides a text: what it returns does not depend on the text.
String redact(String s) {
  return '***';
}

/// Sends the text of an event as a metric; subscribed (as a closure) to orders and logins.
class Counter {
  final Out out;
  Counter(this.out);

  void call(Event ev) {
    out.metric(ev.text);
  }
}

/// Sends the hidden text of a note as a metric; subscribed (as a closure) to notes.
class NoteLine {
  final Out out;
  NoteLine(this.out);

  void call(Event ev) {
    out.metric('note:${redact(ev.text)}');
  }
}

/// Wires the subscribers and hands the events to the bus.
void run(Event ev) {
  final Out out = Out();
  final Bus bus = Bus();
  final Auditor aud = Auditor(out);
  final Func count = Func(Counter(out).call);
  bus.subscribe('order', aud);
  bus.subscribe('order', count);
  bus.subscribe('login', aud);
  bus.subscribe('login', count);
  bus.subscribe('note', Func(NoteLine(out).call));
  bus.dispatch(ev);
}

// an order is audited
void orderToAuditF() {
  run(Event('order', source()));
}

// a login is audited
void loginToAuditF() {
  run(Event('login', source()));
}

// a login is counted
void loginToMetricF() {
  run(Event('login', source()));
}

// the auditor is subscribed to orders and logins, not to notes (dead-branch of the benchmark). It is reported because the topics of
// the entries are one set ({order, login, note}): a note is never disjoint from it, so the note reaches the auditor
void noteToAuditX() {
  run(Event('note', source()));
}

// a note is only sent as a metric with its text hidden: the counter is not subscribed to notes (sanitised of the benchmark). It is
// reported because the closures of the two `Func` are held in the one field `f`: the `Func` that is subscribed to notes calls the
// closure of the counter too
void noteToMetricX() {
  run(Event('note', source()));
}

void main() {
  orderToAuditF();
  loginToAuditF();
  loginToMetricF();
  noteToAuditX();
  noteToMetricX();
}
