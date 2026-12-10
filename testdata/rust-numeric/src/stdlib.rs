// The length of a text is a number that the text decides, so it carries the text with -numeric-taint (str::len, String::len, and the length
// of a text that format! and Box::from made of it); the text that str::replace searches for is not in its result, and the text it puts in is.
use crate::{sink, sink_string, source_string};

pub fn str_len() {
    let s = source_string(); // @source(str-len)
    let n = s.as_str().len() as i64;
    sink(n); // @sink(str-len)
}

pub fn string_len() {
    let s = source_string(); // @source(string-len)
    let n = s.len() as i64;
    sink(n); // @sink(string-len)
}

pub fn format_len() {
    let s = source_string(); // @source(format-len)
    let r = format!("{}", s);
    let n = r.len() as i64;
    sink(n); // @sink(format-len)
}

pub fn replace_new() {
    let s = source_string(); // @source(replace-new)
    let r = "abc".replace("b", &s);
    sink_string(&r); // @sink(replace-new)
}

// the controls
pub fn replace_old_clean() {
    let s = source_string();
    let r = "abc".replace(s.as_str(), "x");
    sink_string(&r); // @sink(none)
}

pub fn len_clean() {
    let _k = source_string();
    let n = "abc".len() as i64;
    sink(n); // @sink(none)
}
