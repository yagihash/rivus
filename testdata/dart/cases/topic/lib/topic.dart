// An event bus that hands an event to the subscribers of its topic (`e.topic == ev.topic`), as the programs of rivus-bench do.
// The cases are named after the function that has the source; the name ends in F (a finding: the flow is real, and must stay),
// X (a finding that the flow does not justify: a known false positive that is still reported; a change that removes it
// renames its case to C here). (cmd/rivus/dart_topic_test.go)
import 'lib.dart';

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

// the event is of the topic the sink subscribed to
void sameF() {
  final b = Bus();
  b.subscribe('a', SinkSub());
  b.dispatch(Event('a', source()));
}

// nobody subscribed to the topic of the event
void unsubscribedX() {
  final b = Bus();
  b.subscribe('a', SinkSub());
  b.subscribe('b', QuietSub());
  b.dispatch(Event('c', source()));
}

// the topic of the event is known, and the bus has no subscriber at all
void emptyX() {
  final b = Bus();
  b.dispatch(Event('a', source()));
}

// the topic is the one of the quiet subscriber, not the sink's: the subscribers are not told apart (they are of one allocation)
void otherTopicX() {
  final b = Bus();
  b.subscribe('a', SinkSub());
  b.subscribe('b', QuietSub());
  b.dispatch(Event('b', source()));
}

// the topic of the event is not known here
void unknownEventF(String t) {
  final b = Bus();
  b.subscribe('a', SinkSub());
  b.dispatch(Event(t, source()));
}

// the topic of a subscriber is not known here
void unknownSubF(String t) {
  final b = Bus();
  b.subscribe(t, SinkSub());
  b.dispatch(Event('c', source()));
}

// the topic is what the source gave, as the text is: it may be the subscriber's
void sourceTopicF() {
  final s = source();
  final b = Bus();
  b.subscribe('a', SinkSub());
  b.dispatch(Event(s, s));
}

// a subscriber that comes later is still a subscriber of the bus
void laterF() {
  final b = Bus();
  final ev = Event('a', source());
  b.subscribe('a', SinkSub());
  b.dispatch(ev);
}

// a subscriber of another topic is beside the one of the event
void twoTopicsF() {
  final b = Bus();
  b.subscribe('a', SinkSub());
  b.subscribe('c', QuietSub());
  b.dispatch(Event('a', source()));
}

// the event goes through a list, and then to the bus
void listedF() {
  final b = Bus();
  b.subscribe('a', SinkSub());
  for (final ev in [Event('a', source())]) {
    b.dispatch(ev);
  }
}

// the topic of the subscriber is given in a variable that is a constant
void viaVariableF() {
  const t = 'a';
  final b = Bus();
  b.subscribe(t, SinkSub());
  b.dispatch(Event('a', source()));
}

// a list of subscribers, an element named by its index: the call goes to every implementation of the interface, not to the type of the element
void listX() {
  final l = <Sub>[QuietSub(), SinkSub()];
  l[0].handle(Event('x', source()));
}
