// A function of the standard library that writes through `&mut self` and answers `()` (or a bool) puts what it is given in the receiver,
// not in the answer: the receiver is read afterwards. A function whose name ends in `_clean` is the control (a constant is pushed).
use std::ffi::OsString;
use std::path::PathBuf;

use crate::{sink_os, sink_path, source_str};

pub fn path_push() {
    let mut b = PathBuf::from("/srv");
    b.push(source_str()); // @source(path-push)
    sink_path(b); // @sink(path-push)
}

pub fn path_push_clean() {
    let mut b = PathBuf::from("/srv");
    b.push("static");
    sink_path(b); // @sink(none)
}

pub fn path_set_file_name() {
    let mut b = PathBuf::from("/srv/a");
    b.set_file_name(source_str()); // @source(path-set-file-name)
    sink_path(b); // @sink(path-set-file-name)
}

pub fn path_set_file_name_clean() {
    let mut b = PathBuf::from("/srv/a");
    b.set_file_name("b");
    sink_path(b); // @sink(none)
}

pub fn path_set_extension() {
    let mut b = PathBuf::from("/srv/a");
    b.set_extension(source_str()); // @source(path-set-extension)
    sink_path(b); // @sink(path-set-extension)
}

pub fn path_set_extension_clean() {
    let mut b = PathBuf::from("/srv/a");
    b.set_extension("txt");
    sink_path(b); // @sink(none)
}

pub fn os_push() {
    let mut o = OsString::from("/srv");
    o.push(source_str()); // @source(os-push)
    sink_os(o); // @sink(os-push)
}

pub fn os_push_clean() {
    let mut o = OsString::from("/srv");
    o.push("static");
    sink_os(o); // @sink(none)
}
