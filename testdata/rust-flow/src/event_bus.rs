// The shapes behind the controls of rivus-bench's eventbus (Rust) that rivus reports today. A function whose name ends in `_clean` is
// a control that is quiet; the lines with `@fp` are what rivus reports wrongly now, and each is pinned so that a change to the cause is seen.
//
// 1. The field that does not hold the value. A struct that goes through `Vec::push`, `vec![]`, `Box::new`, or a channel (the models of
//    these put the whole argument into the result) gives its other field the taint of the one that holds the source: the events of the
//    bus keep their text apart from their topic, and the dead letters write the topic.
// 2. The topic that is compared. `if self.topic == ev.topic` is not decided for Rust (the drop of a branch for an equality of
//    constants is Dart's only), and when the events are in one list the topics of all of them are the topic of each.
// 3. The subscriber that is called. A call of a trait method on a `dyn` goes to every impl of the trait, not to the one that the
//    object is. The cases of 2 each have a trait with one impl (or none: a method of the type), so that this does not add a report
//    to their line; `dyn_every_impl` is the case of 3.
use crate::{sink_str, source_str};
use std::sync::mpsc;

pub struct Event {
    pub topic: String,
    pub text: String,
}

fn event_with_source() -> Event {
    Event { topic: String::from("t"), text: source_str() } // @source(bus-text)
}

// 1. the field that does not hold the value

pub fn vec_push_other_field() {
    let mut evs = Vec::new();
    evs.push(Event { topic: String::from("t"), text: source_str() });
    sink_str(evs[0].topic.clone()); // @sink(none) @fp
}

pub fn vec_macro_other_field() {
    let evs = vec![Event { topic: String::from("t"), text: source_str() }];
    for ev in evs {
        sink_str(ev.topic.clone()); // @sink(none) @fp
    }
}

pub fn box_new_other_field() {
    let b = Box::new(Event { topic: String::from("t"), text: source_str() });
    sink_str(b.topic.clone()); // @sink(none) @fp
}

pub fn channel_other_field() {
    let (tx, rx) = mpsc::channel();
    tx.send(Event { topic: String::from("t"), text: source_str() }).unwrap();
    let ev = rx.recv().unwrap();
    sink_str(ev.topic.clone()); // @sink(none) @fp
}

// the field that holds the value is found through all of them
pub fn vec_push_same_field() {
    let mut evs = Vec::new();
    evs.push(Event { topic: String::from("t"), text: source_str() }); // @source(bus-push-text)
    sink_str(evs[0].text.clone()); // @sink(bus-push-text)
}

pub fn channel_same_field() {
    let (tx, rx) = mpsc::channel();
    tx.send(event_with_source()).unwrap();
    let ev = rx.recv().unwrap();
    sink_str(ev.text.clone()); // @sink(bus-text)
}

// the controls that are quiet: an array literal with a constant index and a function that builds the struct keep the field apart
pub fn array_literal_other_field_clean() {
    let evs = [Event { topic: String::from("t"), text: source_str() }];
    sink_str(evs[0].topic.clone()); // @sink(none)
}

pub fn function_builds_other_field_clean() {
    let ev = event_with_source();
    sink_str(ev.topic.clone()); // @sink(none)
}

// 2. and 3. the topic that is compared, the subscriber that is called

// each case has a subscriber with a sink of its own, and a trait of its own (the field's is a method of the type), so that a change
// to one cause shows in its own line
pub struct PrinterField;

impl PrinterField {
    fn handle(&mut self, ev: &Event) {
        sink_str(ev.text.clone()); // @sink(none) @fp
    }
}

pub trait Subscriber {
    fn handle(&mut self, ev: &Event);
}

pub struct PrinterVec;

impl Subscriber for PrinterVec {
    fn handle(&mut self, ev: &Event) {
        sink_str(ev.text.clone()); // @sink(none) @fp
    }
}

pub trait ListSubscriber {
    fn handle(&mut self, ev: &Event);
}

pub struct PrinterList;

impl ListSubscriber for PrinterList {
    fn handle(&mut self, ev: &Event) {
        sink_str(ev.text.clone()); // @sink(none) @fp
    }
}

// a subscriber of "order" and an event of "note": the two topics are constants that have nothing in common
pub struct One {
    topic: &'static str,
    sub: PrinterField,
}

impl One {
    fn dispatch(&mut self, ev: &Event) {
        if self.topic == ev.topic {
            self.sub.handle(ev);
        }
    }
}

pub fn guard_field() {
    let mut one = One { topic: "order", sub: PrinterField };
    one.dispatch(&Event { topic: String::from("note"), text: source_str() });
}

pub struct Bus {
    subs: Vec<(&'static str, Box<dyn Subscriber>)>,
}

impl Bus {
    fn new() -> Bus {
        Bus { subs: Vec::new() }
    }

    fn subscribe(&mut self, topic: &'static str, s: Box<dyn Subscriber>) {
        self.subs.push((topic, s));
    }

    fn dispatch(&mut self, ev: &Event) {
        for (topic, sub) in self.subs.iter_mut() {
            if *topic == ev.topic {
                sub.handle(ev);
            }
        }
    }
}

// the same, with the subscriber and its topic as an element of a list
pub fn guard_vec() {
    let mut b = Bus::new();
    b.subscribe("order", Box::new(PrinterVec));
    b.dispatch(&Event { topic: String::from("note"), text: source_str() });
}

pub struct ListBus {
    subs: Vec<(&'static str, Box<dyn ListSubscriber>)>,
}

impl ListBus {
    fn dispatch(&mut self, ev: &Event) {
        for (topic, sub) in self.subs.iter_mut() {
            if *topic == ev.topic {
                sub.handle(ev);
            }
        }
    }
}

// the events are in one list: the topic of the event with the source is one of two, and "order" is one of them
pub fn guard_list() {
    let mut b = ListBus { subs: vec![("order", Box::new(PrinterList))] };
    let evs = vec![
        Event { topic: String::from("order"), text: String::new() },
        Event { topic: String::from("note"), text: source_str() },
    ];
    for ev in evs {
        b.dispatch(&ev);
    }
}

// the object of the call is a Silent, and the call is taken to go to Loud too
pub trait Handler {
    fn on(&mut self, ev: &Event);
}

pub struct Loud;

impl Handler for Loud {
    fn on(&mut self, ev: &Event) {
        sink_str(ev.text.clone()); // @sink(none) @fp
    }
}

pub struct Silent;

impl Handler for Silent {
    fn on(&mut self, _ev: &Event) {}
}

pub fn dyn_every_impl() {
    let mut h: Box<dyn Handler> = Box::new(Silent);
    h.on(&Event { topic: String::from("t"), text: source_str() });
}
