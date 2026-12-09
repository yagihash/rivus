mod assign_op;
mod async_await;
mod slice;
mod thread;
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
    assign_op::add_assign_ref();
    assign_op::for_array_sum();
    assign_op::for_array_sum_clean();
    slice::slice_of_array();
    slice::slice_of_array_clean();
    thread::spawn_join();
    thread::spawn_join_clean();
    async_await::async_fn();
    async_await::async_block();
    async_await::await_in_block();
}
