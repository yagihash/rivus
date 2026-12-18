// A struct that goes through a call of the standard library that only moves it (`Vec::push`) keeps its fields apart: the other field of
// what comes out of the container is not the one that was written.
use crate::{sink, sink_str, source, source_str};

#[derive(Clone)]
pub struct Frame {
    pub n: i64,
    pub text: String,
}

// the field that was pushed is read back: found
pub fn push_get_same_field() {
    let mut v: Vec<Frame> = Vec::new();
    v.push(Frame { n: source(), text: String::new() }); // @source(flat-push-same)
    sink(v[0].n); // @sink(flat-push-same)
}

// the other field is not
pub fn push_get_other_field() {
    let mut v: Vec<Frame> = Vec::new();
    v.push(Frame { n: source(), text: String::new() });
    sink_str(v[0].text.clone()); // @sink(none)
}

pub struct Conn {
    inbox: Vec<Frame>,
    pos: usize,
}

impl Conn {
    pub fn push(&mut self, f: Frame) {
        self.inbox.push(f);
    }
    pub fn read(&mut self) -> Option<Frame> {
        let f = self.inbox.get(self.pos)?.clone();
        self.pos += 1;
        Some(f)
    }
    pub fn first(&self) -> &Frame {
        &self.inbox[0]
    }
}

// the same through a method of the project that pushes in a field: the field that was written is found, the other is not
pub fn field_push_same_field() {
    let mut c = Conn { inbox: Vec::new(), pos: 0 };
    c.push(Frame { n: source(), text: String::new() }); // @source(flat-conn-same)
    sink(c.first().n); // @sink(flat-conn-same)
}

pub fn field_push_other_field() {
    let mut c = Conn { inbox: Vec::new(), pos: 0 };
    c.push(Frame { n: source(), text: String::new() });
    sink_str(c.first().text.clone()); // @sink(none)
}

pub fn field_push_text() {
    let mut c = Conn { inbox: Vec::new(), pos: 0 };
    c.push(Frame { n: 0, text: source_str() }); // @source(flat-conn-text)
    sink_str(c.first().text.clone()); // @sink(flat-conn-text)
}

// the same through `get(..)?.clone()`: the `?` wraps the value in a ControlFlow, which does not make the path of what the parameter holds longer
pub fn field_push_read() {
    let mut c = Conn { inbox: Vec::new(), pos: 0 };
    c.push(Frame { n: source(), text: String::new() }); // @source(flat-conn-read)
    let f = c.read().unwrap();
    sink(f.n); // @sink(flat-conn-read)
}

pub fn field_push_read_other() {
    let mut c = Conn { inbox: Vec::new(), pos: 0 };
    c.push(Frame { n: source(), text: String::new() });
    let f = c.read().unwrap();
    sink_str(f.text.clone()); // @sink(none)
}
