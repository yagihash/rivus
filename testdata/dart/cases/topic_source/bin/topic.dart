// An event bus that hands an event to the subscribers of its topic (`e.topic == ev.topic`), as the programs of rivus-bench do.
// The cases are named after the function that has the source; the name ends in F (a finding: the flow is real, and must stay),
// C (no finding: the flow is not real, and rivus sees it) or X (a finding that the flow does not justify: a known false positive that
// is still reported; the change that removes it renames its case to C).
// The topic of an event is what the source gave: not a constant.
// (cmd/rivus/dart_topic_test.go)
import 'package:topic_source/lib.dart';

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

// the topic is what the source gave, as the text is: it may be the subscriber's
void sourceTopicF() {
  final s = source();
  final b = Bus();
  b.subscribe('a', SinkSub());
  b.dispatch(Event(s, s));
}

void main(List<String> args) {
  sourceTopicF();
}
