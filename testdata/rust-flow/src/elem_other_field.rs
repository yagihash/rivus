// A write to one field of an object that a container holds, through an element of the container: the other field of the
// same object must not get the value (the shape of the element is kept on the way
// through Index::index), and the field that was written is found.
use std::collections::HashMap;

use crate::{sink, source};

pub struct Pair {
    pub f: i64,
    pub g: i64,
}

fn pair() -> Pair {
    Pair { f: 0, g: 0 }
}

pub fn for_mut_ref_same_field() {
    let mut ps = vec![pair()];
    for p in &mut ps {
        p.g = source(); // @source(for-mut-ref-g)
    }
    sink(ps[0].g); // @sink(for-mut-ref-g)
}

pub fn for_mut_ref_other_field() {
    let mut ps = vec![pair()];
    for p in &mut ps {
        p.g = source();
    }
    sink(ps[0].f); // @sink(none)
}

pub fn iter_mut_same_field() {
    let mut ps = vec![pair()];
    for p in ps.iter_mut() {
        p.g = source(); // @source(iter-mut-g)
    }
    sink(ps[0].g); // @sink(iter-mut-g)
}

pub fn iter_mut_other_field() {
    let mut ps = vec![pair()];
    for p in ps.iter_mut() {
        p.g = source();
    }
    sink(ps[0].f); // @sink(none)
}

pub fn values_mut_same_field() {
    let mut m: HashMap<i64, Pair> = HashMap::new();
    m.insert(0, pair());
    for v in m.values_mut() {
        v.g = source(); // @source(values-mut-g)
    }
    sink(m[&0].g); // @sink(values-mut-g)
}

pub fn values_mut_other_field() {
    let mut m: HashMap<i64, Pair> = HashMap::new();
    m.insert(0, pair());
    for v in m.values_mut() {
        v.g = source();
    }
    sink(m[&0].f); // @sink(none)
}

pub fn index_write_same_field() {
    let mut ps = vec![pair()];
    ps[0].g = source(); // @source(index-write-g)
    sink(ps[0].g); // @sink(index-write-g)
}

pub fn index_write_other_field() {
    let mut ps = vec![pair()];
    ps[0].g = source();
    sink(ps[0].f); // @sink(none)
}

pub fn ref_mut_index_same_field() {
    let mut ps = vec![pair()];
    let p = &mut ps[0];
    p.g = source(); // @source(ref-mut-index-g)
    sink(ps[0].g); // @sink(ref-mut-index-g)
}

pub fn ref_mut_index_other_field() {
    let mut ps = vec![pair()];
    let p = &mut ps[0];
    p.g = source();
    sink(ps[0].f); // @sink(none)
}

pub fn first_mut_same_field() {
    let mut ps = vec![pair()];
    if let Some(p) = ps.first_mut() {
        p.g = source(); // @source(first-mut-g)
    }
    sink(ps[0].g); // @sink(first-mut-g)
}

pub fn first_mut_other_field() {
    let mut ps = vec![pair()];
    if let Some(p) = ps.first_mut() {
        p.g = source();
    }
    sink(ps[0].f); // @sink(none)
}

pub fn map_iter_mut_for_each_same_field() {
    let mut m: HashMap<i64, Pair> = HashMap::new();
    m.insert(0, pair());
    let s = source(); // @source(map-for-each-g)
    m.iter_mut().for_each(|e| {
        e.1.g = s;
    });
    sink(m[&0].g); // @sink(map-for-each-g)
}

pub fn map_iter_mut_for_each_other_field() {
    let mut m: HashMap<i64, Pair> = HashMap::new();
    m.insert(0, pair());
    let s = source();
    m.iter_mut().for_each(|e| {
        e.1.g = s;
    });
    sink(m[&0].f); // @sink(none)
}

pub fn push_then_index_same_field() {
    let mut ps: Vec<Pair> = Vec::new();
    ps.push(Pair { f: 0, g: source() }); // @source(push-index-g)
    sink(ps[0].g); // @sink(push-index-g)
}

pub fn index_then_write_own_field() {
    let mut ps: Vec<Pair> = Vec::new();
    ps.push(pair());
    let i = 0;
    ps[i].g = source(); // @source(index-write-own-g)
    sink(ps[i].g.clone()); // @sink(index-write-own-g)
}

pub struct File {
    pub path: String,
    pub content: i64,
}

pub struct Fs {
    files: Vec<File>,
}

impl Fs {
    fn find(&self, path: &str) -> Option<usize> {
        for (i, f) in self.files.iter().enumerate() {
            if f.path == path {
                return Some(i);
            }
        }
        None
    }

    fn read_all(&self, path: &str) -> i64 {
        match self.find(path) {
            Some(i) => self.files[i].content,
            None => 0,
        }
    }

    fn write_file(&mut self, path: &str, content: i64) {
        match self.find(path) {
            Some(i) => self.files[i].content = content,
            None => self.files.push(File { path: path.to_string(), content: content }),
        }
    }
}

pub fn fs_write_read() {
    let mut fs = Fs { files: Vec::new() };
    let line = source(); // @source(fs-write-read)
    fs.write_file("a", line);
    fs.write_file("a", line);
    sink(fs.read_all("a")); // @sink(fs-write-read)
}
