struct T {
    read: String,
    written: String,
    declared: String,
}

// No T is made: nothing but the declaration names the field `declared`.
fn use_it(t: &mut T) -> String {
    t.written = String::from("x");
    t.read.clone()
}

fn main() {
    let f: fn(&mut T) -> String = use_it;
    println!("{}", std::mem::size_of_val(&f));
}
