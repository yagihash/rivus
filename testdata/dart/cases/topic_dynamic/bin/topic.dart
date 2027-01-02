// An event bus that hands an event to the subscribers of its topic (`e.topic == ev.topic`), as the programs of rivus-bench do.
// The cases are named after the function that has the source; the name ends in F (a finding: the flow is real, and must stay),
// C (no finding: the flow is not real, and rivus sees it) or X (a finding that the flow does not justify: a known false positive that
// is still reported; the change that removes it renames its case to C).
// The topic of an event is written through a dynamic receiver after the event is made: the field is not decided.
// (cmd/rivus/dart_topic_test.go)
import 'package:topic_dynamic/lib.dart';

class Event {
  String topic;
  final String text;
  Event(this.topic, this.text);
}

abstract class Sub {
  void handle(Event ev);
}

class SinkSub implements Sub {
  @override
  void handle(Event ev) {
    sink(ev.text);
  }
}

class QuietSub implements Sub {
  @override
  void handle(Event ev) {}
}

class Entry {
  final String topic;
  final Sub sub;
  Entry(this.topic, this.sub);
}

class Bus {
  final List<Entry> subs = [];

  void subscribe(String topic, Sub s) {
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

// the topic is changed through a dynamic receiver, to the subscriber's: the flow is real (the field is not final, so the write runs)
void retag(dynamic e, String t) {
  e.topic = t;
}

void dynamicWriteF(String t) {
  final b = Bus();
  b.subscribe('a', SinkSub());
  final ev = Event('z', source());
  retag(ev, t);
  b.dispatch(ev);
}

// the topic is read through a dynamic receiver
void dynamicReadF() {
  final b = Bus();
  b.subscribe('a', SinkSub());
  final ev = Event('a', source());
  final dynamic d = ev;
  if (d.topic == 'a') {
    b.dispatch(ev);
  }
}

void main(List<String> args) {
  dynamicWriteF(args.first);
  dynamicReadF();
}
