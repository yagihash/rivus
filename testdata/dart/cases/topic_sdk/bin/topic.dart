// An event bus that hands an event to the subscribers of its topic (`e.topic == ev.topic`), as in topic/. The cases are named after the
// function that has the source; F is a finding that must stay, C is none.
// A method that a class implements for a type of the SDK (`Sink.add`) is called by the SDK with what no call in the program passes:
// the topic it is given is not the constants of the calls we see (the control is topic_sdk_control).
// (cmd/rivus/dart_topic_test.go)
import 'package:topic_sdk/lib.dart';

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

// the SDK calls add with its own topics (a StringConversionSink, a stream's pipe): the topic is not 'z'
class Tagger implements Sink<String> {
  final Bus bus;
  final String text;
  Tagger(this.bus, this.text);

  @override
  void add(String t) {
    bus.dispatch(Event(t, text));
  }

  @override
  void close() {}
}

void sdkAddF() {
  final b = Bus();
  b.subscribe('a', SinkSub());
  final s = Tagger(b, source());
  s.add('z');
}

void main() {
  sdkAddF();
}
