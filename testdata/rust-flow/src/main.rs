mod try_op;

pub fn source() -> i64 {
    7
}

pub fn sink(_v: i64) {}

fn main() {
    try_op::try_ok();
    try_op::try_err();
    try_op::try_some();
    try_op::try_ok_clean();
}
