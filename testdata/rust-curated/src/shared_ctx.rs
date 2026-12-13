use crate::{sink, source};

// Two limits of the same kind: what a closure calls is not told apart by the caller that made or filled it. The callee of a call
// is every function or closure that fits its type, and what narrows them (the guards of the dispatch, the receiver that is a
// parameter) does not reach a function value that was captured or put in a list. The two shapes below each have a flow that is
// there (`@sink`), and a control whose source reaches the same sink and should not (`@nosink` with `@fp`, XTALK). When the
// callees are told apart by the caller, the controls are quiet and the `@fp` are to be removed.
// Each shape has a message type of its own, so that the closures of the other files are not its callees.

// 1. One maker, two functions: the function that is given to the maker is the callee of every closure the maker makes.
pub struct MakerMsg(pub String);

type MakerH = Box<dyn Fn(&MakerMsg)>;

fn make_caller(f: MakerH) -> MakerH {
    Box::new(move |m| f(m))
}

fn maker_to_sink(m: &MakerMsg) {
    sink(&m.0); // @sink(shared-maker) @nosink(shared-maker-quiet) @fp
}

fn maker_to_nothing(_m: &MakerMsg) {}

pub fn maker_reaches() {
    let c = make_caller(Box::new(maker_to_sink));
    c(&MakerMsg(source())); // @source(shared-maker)
}

// the control: the same maker is given a function that does not reach a sink
pub fn maker_quiet() {
    let c = make_caller(Box::new(maker_to_nothing));
    let s = source(); // @source(shared-maker-quiet)
    c(&MakerMsg(s.clone()));
    sink(&s); // @sink(shared-maker-quiet)
}

// 2. Two lists, one helper: the helper calls the closures of the list it is given, and the callees are those of both lists.
pub struct ListMsg(pub String);

type ListH = Box<dyn FnMut(&ListMsg)>;

fn invoke(hs: &mut Vec<(&'static str, ListH)>, m: &ListMsg) {
    for (_name, h) in hs.iter_mut() {
        h(m);
    }
}

pub fn list_reaches() {
    let mut hs: Vec<(&'static str, ListH)> = Vec::new();
    hs.push(("a", Box::new(|m: &ListMsg| sink(&m.0)))); // @sink(shared-list) @nosink(shared-list-quiet) @fp
    invoke(&mut hs, &ListMsg(source())); // @source(shared-list)
}

// the control: the list holds a closure that does not reach a sink, and is called by the same helper
pub fn list_quiet() {
    let mut hs: Vec<(&'static str, ListH)> = Vec::new();
    hs.push(("b", Box::new(|_m: &ListMsg| {})));
    let s = source(); // @source(shared-list-quiet)
    invoke(&mut hs, &ListMsg(s.clone()));
    sink(&s); // @sink(shared-list-quiet)
}
