fn t9() {}

// on_the_spot calls a closure that it makes in the call: the one callee that the code names, so the call is static.
fn on_the_spot() {
    (|| t9())();
}

fn main() {
    on_the_spot();
}
