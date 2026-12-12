mod cases;

pub fn source() -> i64 {
    7
}
pub fn source_str() -> String {
    String::from("x")
}
pub fn source_bool() -> bool {
    true
}

pub fn sink(_v: i64) {}
pub fn sink_str(_v: String) {}
pub fn sink_bool(_v: bool) {}

fn main() {
    cases::copy_number();
    cases::copy_string();
    cases::copy_bool();
    cases::copy_through_helper();
    cases::copy_two_captures();
    cases::keep_arc_mutex();
    cases::keep_struct();
    cases::keep_box();
    cases::keep_channel();
    cases::keep_vec();
}
