// An event bus that hands an event to the subscribers of its topic (`e.topic == ev.topic`), as the programs of rivus-bench do.
// The cases are named after the function that has the source; the name ends in F (a finding: the flow is real, and must stay),
// C (no finding: the flow is not real, and rivus sees it) or X (a finding that the flow does not justify: a known false positive that
// is still reported; the change that removes it renames its case to C).
// Every topic here is a constant of the program, and the program starts at main.
// (cmd/rivus/dart_topic_test.go)
import 'package:topic/lib.dart';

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
void unsubscribedC() {
  final b = Bus();
  b.subscribe('a', SinkSub());
  b.subscribe('b', QuietSub());
  b.dispatch(Event('z', source()));
}

// the bus has no subscriber at all, but the topics of the subscribers are told by the class (the other cases subscribe to 'a'): not decided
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
  b.subscribe('d', QuietSub());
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

void main(List<String> args) {
  sameF();
  unsubscribedC();
  emptyX();
  otherTopicX();
  laterF();
  twoTopicsF();
  listedF();
  viaVariableF();
  listX();
}
