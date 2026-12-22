//! A library that takes a callback that the caller may leave out. The rules of the fixture replace its bodies.

pub fn send<F: Fn(&str)>(_m: String, _f: Option<F>) {}

pub fn send_ptr(_m: String, _f: Option<fn(&str)>) {}
