// An event bus that hands an event to the subscribers of its topic (`e.topic == ev.topic`), as in topic/. The cases are named after the
// function that has the source; F is a finding that must stay, C is none.
// The control of topic_sdk: a class that implements a type of the SDK, and does not feed the topic. The method that passes the topic is
// of a class that has no SDK supertype, called only where we see it, so its topic is decided.
// (cmd/rivus/dart_topic_test.go)
import 'package:topic_sdk_control/lib.dart';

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

// a class that implements a type of the SDK, and has nothing to do with the topic: it does not make the topic of the events unknown
class Level implements Comparable<Level> {
  final int n;
  Level(this.n);

  @override
  int compareTo(Level other) => n - other.n;
}

// the same method of a class the SDK knows nothing of: the only call passes 'z'
class Plain {
  final Bus bus;
  final String text;
  Plain(this.bus, this.text);

  void add(String t) {
    bus.dispatch(Event(t, text));
  }
}

void plainAddC() {
  final b = Bus();
  b.subscribe('a', SinkSub());
  final p = Plain(b, source());
  p.add('z');
}

void main() {
  [Level(2), Level(1)].sort();
  plainAddC();
}
