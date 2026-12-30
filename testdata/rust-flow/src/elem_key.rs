// The elements of a Vec of triples that a loop finds by the key (`for e in es { if e.0 == want { .. } }`) have a cell for each constant key, as the
// values of a map do: what is put in the element of "a" is not read from the element of "b". A function whose name ends in `_clean` is the control.
// The triple (`(&str, i64, u8)`) is a type of its own: the pairs of map_pairs_keys.rs are in arrays that a map is made of, which are read by their
// indexes and give the type up.
use crate::{sink, sink_str, source, source_str};

fn find_int(es: &[(&str, i64, u8)], want: &str) -> i64 {
    for e in es {
        if e.0 == want {
            return e.1.clone();
        }
    }
    30
}

pub fn find_hit() {
    let es = vec![("a", source(), 0), ("b", 20, 0)]; // @source(elem-key-find)
    sink(find_int(&es, "a")); // @sink(elem-key-find)
}

pub fn find_other_clean() {
    let es = vec![("a", source(), 0), ("b", 20, 0)];
    sink(find_int(&es, "b")); // @sink(none)
}

pub fn find_second() {
    let es = vec![("a", 10, 0), ("b", source(), 0)]; // @source(elem-key-find-second)
    sink(find_int(&es, "b")); // @sink(elem-key-find-second)
}

fn find_string(es: &[(&str, String, u8)], want: &str) -> String {
    for e in es {
        if e.0 == want {
            return e.1.clone();
        }
    }
    "c30".to_string()
}

pub fn find_string_hit() {
    let es = vec![("a", source_str(), 0), ("b", "c20".to_string(), 0)]; // @source(elem-key-find-str)
    sink_str(find_string(&es, "a")); // @sink(elem-key-find-str)
}

pub fn find_string_other_clean() {
    let es = vec![("a", source_str(), 0), ("b", "c20".to_string(), 0)];
    sink_str(find_string(&es, "b")); // @sink(none)
}

// the loop answers with an Option: the miss is the other arm
fn find_miss(es: &[(&str, i64, u8)], want: &str) -> Option<i64> {
    for e in es {
        if e.0 == want {
            return Some(e.1.clone());
        }
    }
    None
}

pub fn miss_hit() {
    let es = vec![("a", source(), 0)]; // @source(elem-key-miss)
    let v = match find_miss(&es, "a") {
        Some(v) => v,
        None => 20,
    };
    sink(v); // @sink(elem-key-miss)
}

pub fn miss_other_clean() {
    let es = vec![("a", source(), 0)];
    let v = match find_miss(&es, "b") {
        Some(v) => v,
        None => 20,
    };
    sink(v); // @sink(none)
}

// a key that is not a constant is any key: the element of "a" may be the one
pub fn find_key_unknown() {
    let k = std::env::args().next().unwrap_or_default();
    let es = vec![("a", source(), 0), ("b", 20, 0)]; // @source(elem-key-unknown)
    sink(find_int(&es, &k)); // @sink(elem-key-unknown)
}

// the Vec is not made by `vec![..]`: a push, a collect and a clone put the elements in cells that the keys do not name, which a read of any key sees
pub fn find_pushed() {
    let mut es: Vec<(&str, i64, u8)> = Vec::new();
    es.push(("a", source(), 0)); // @source(elem-key-pushed)
    es.push(("b", 20, 0));
    sink(find_int(&es, "a")); // @sink(elem-key-pushed)
}

pub fn find_collected() {
    let es: Vec<(&str, i64, u8)> = vec![("a", source(), 0)].into_iter().collect(); // @source(elem-key-collected)
    sink(find_int(&es, "a")); // @sink(elem-key-collected)
}

pub fn find_cloned() {
    let es = vec![("a", source(), 0)]; // @source(elem-key-cloned)
    let fs = es.clone();
    sink(find_int(&fs, "a")); // @sink(elem-key-cloned)
}

// the key of an element that is written after it is made moves the element to another key: the type has no cells of keys (a type of its own,
// since the type is given up for the whole program)
fn find_u16(es: &[(&str, i64, u16)], want: &str) -> i64 {
    for e in es {
        if e.0 == want {
            return e.1.clone();
        }
    }
    30
}

pub fn find_key_rewritten() {
    let mut es = vec![("a", source(), 1u16), ("b", 20, 2u16)]; // @source(elem-key-rewritten)
    for e in es.iter_mut() {
        e.0 = "b";
    }
    sink(find_u16(&es, "b")); // @sink(elem-key-rewritten)
}

// an element that is written through a `&mut` after it is made may not be written in the cell of its key: a read of the type
// sees every cell and the element as it is (each case has a type of its own). `e.0` is the field that the loop compares, `e.1`
// is what is written.
macro_rules! find_by_key {
    ($name:ident, $last:ty) => {
        fn $name(es: &[(&str, i64, $last)], want: &str) -> i64 {
            for e in es {
                if e.0 == want {
                    return e.1.clone();
                }
            }
            30
        }
    };
}
find_by_key!(find_u32, u32);
find_by_key!(find_u64, u64);
find_by_key!(find_i8, i8);
find_by_key!(find_i16, i16);

pub fn find_iter_mut_written() {
    let mut es = vec![("a", 10, 1u32)];
    for e in es.iter_mut() {
        e.1 = source(); // @source(elem-key-iter-mut)
    }
    sink(find_u32(&es, "a")); // @sink(elem-key-iter-mut)
}

pub fn find_first_mut_written() {
    let mut es = vec![("a", 10, 1u64)];
    if let Some(e) = es.first_mut() {
        e.1 = source(); // @source(elem-key-first-mut)
    }
    sink(find_u64(&es, "a")); // @sink(elem-key-first-mut)
}

fn set_to<T>(at: &mut T, v: T) {
    *at = v;
}

pub fn find_helper_written() {
    let mut es = vec![("a", 10, 1i8)];
    for e in es.iter_mut() {
        set_to(e, ("a", source(), 1i8)); // @source(elem-key-helper)
    }
    sink(find_i8(&es, "a")); // @sink(elem-key-helper)
}

// a write through `&mut [T]` at an index that is not constant lands in the cells of the keys only: a `&mut` of the type that is
// made elsewhere (here to read) does not take them away from the read
fn set_all(s: &mut [(&str, i64, i16)]) {
    for i in 0..s.len() {
        s[i].1 = source(); // @source(elem-key-index-write)
    }
}

pub fn find_index_written() {
    let mut es = vec![("a", 10, 1i16)];
    set_all(&mut es);
    for e in es.iter_mut() {
        let _ = e.2;
    }
    sink(find_i16(&es, "a")); // @sink(elem-key-index-write)
}
