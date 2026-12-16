// A struct that holds a `&mut` in a field and is put in a `Box`: a method that writes through the field writes to the variable the reference was
// taken from, as it does when the struct is not boxed (`Box::new` hands the pointers of its argument to the box).
use crate::{sink, sink_str, source, source_str};

struct Store<'a> {
    q: &'a mut i64,
    other: i64,
}

impl Store<'_> {
    fn put(&mut self, v: i64) {
        *self.q = v;
    }
}

trait Receiver {
    fn put(&mut self, v: i64);
}

impl Receiver for Store<'_> {
    fn put(&mut self, v: i64) {
        *self.q = v;
    }
}

pub fn boxed_struct() {
    let mut q = 0;
    {
        let mut b = Box::new(Store { q: &mut q, other: 0 });
        b.put(source()); // @source(box-mut-field)
    }
    sink(q); // @sink(box-mut-field)
}

pub fn boxed_dyn() {
    let mut q = 0;
    {
        let mut b: Box<dyn Receiver> = Box::new(Store { q: &mut q, other: 0 });
        b.put(source()); // @source(box-mut-dyn)
    }
    sink(q); // @sink(box-mut-dyn)
}

pub fn struct_in_variable() {
    let mut q = 0;
    {
        let s = Store { q: &mut q, other: 0 };
        let mut b = Box::new(s);
        b.put(source()); // @source(box-mut-variable)
    }
    sink(q); // @sink(box-mut-variable)
}

fn put_boxed(mut b: Box<Store>) {
    b.put(source()); // @source(box-mut-moved)
}

pub fn box_moved() {
    let mut q = 0;
    {
        let b = Box::new(Store { q: &mut q, other: 0 });
        put_boxed(b);
    }
    sink(q); // @sink(box-mut-moved)
}

// the controls: the reference the box holds is to another variable than the one that is read, and the other field of the struct is not the one written
pub fn boxed_other_variable_clean() {
    let q = 0;
    let mut r = 0;
    {
        let mut b = Box::new(Store { q: &mut r, other: 0 });
        b.put(source());
    }
    sink(q); // @sink(none)
}

pub fn boxed_other_field_clean() {
    let mut q = 0;
    let mut b = Box::new(Store { q: &mut q, other: 0 });
    b.put(source());
    sink(b.other); // @sink(none)
}

// what a boxed service answers: the field that is written from the source is read, the other field of the answer is not
struct Reply {
    body: String,
    push: String,
}

trait Service {
    fn handle(&mut self, note: String) -> Reply;
}

struct Saver<'a> {
    log: &'a mut String,
}

impl Service for Saver<'_> {
    fn handle(&mut self, note: String) -> Reply {
        *self.log = note.clone();
        Reply { body: String::from("created"), push: note }
    }
}

pub fn boxed_service_push() {
    let mut log = String::new();
    let res = {
        let mut s: Box<dyn Service> = Box::new(Saver { log: &mut log });
        s.handle(source_str()) // @source(box-service-push)
    };
    sink_str(res.push); // @sink(box-service-push)
}

pub fn boxed_service_body_clean() {
    let mut log = String::new();
    let res = {
        let mut s: Box<dyn Service> = Box::new(Saver { log: &mut log });
        s.handle(source_str())
    };
    sink_str(res.body); // @sink(none)
}

pub fn boxed_service_log() {
    let mut log = String::new();
    {
        let mut s: Box<dyn Service> = Box::new(Saver { log: &mut log });
        s.handle(source_str()); // @source(box-service-log)
    }
    sink_str(log); // @sink(box-service-log)
}

// the class of a note: every arm gives a constant, so what it returns is not the note
fn class(note: &str) -> &'static str {
    match note {
        "urgent" | "later" => "std",
        _ => "std",
    }
}

pub fn class_of_note_clean() {
    let note = source_str();
    let body = format!("created {}", class(&note));
    sink_str(body); // @sink(none)
}

pub fn boxed_service_class_clean() {
    let mut log = String::new();
    let mut s: Box<dyn Service> = Box::new(Saver { log: &mut log });
    let res = s.handle(source_str());
    let body = format!("created {}", class(&res.push));
    sink_str(body); // @sink(none)
}
