mod cmp;
mod stdlib;

pub fn source() -> i64 {
    7
}

pub fn source_string() -> String {
    String::from("x")
}

pub fn sink(_v: i64) {}

pub fn sink_string(_s: &str) {}

fn main() {
    cmp::int_lt();
    cmp::string_lt();
    cmp::overloaded_eq();
    cmp::int_lt_clean();
    cmp::string_lt_clean();
    stdlib::str_len();
    stdlib::string_len();
    stdlib::format_len();
    stdlib::replace_new();
    stdlib::replace_old_clean();
    stdlib::len_clean();
}
