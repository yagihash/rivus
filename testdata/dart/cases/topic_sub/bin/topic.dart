// An event bus that hands an event to the subscribers of its topic (`e.topic == ev.topic`), as the programs of rivus-bench do.
// The cases are named after the function that has the source; the name ends in F (a finding: the flow is real, and must stay),
// C (no finding: the flow is not real, and rivus sees it) or X (a finding that the flow does not justify: a known false positive that
// is still reported; the change that removes it renames its case to C).
// The topic of a subscriber is a parameter that main fills with what it is given: not a constant.
// (cmd/rivus/dart_topic_test.go)
import 'package:topic_sub/lib.dart';

class Event {
  final String topic;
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

// the topic of a subscriber is not known here
void unknownSubF(String t) {
  final b = Bus();
  b.subscribe(t, SinkSub());
  b.dispatch(Event('c', source()));
}

void main(List<String> args) {
  unknownSubF(args.first);
}
