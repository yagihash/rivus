// A derived `eq` of a generic struct calls `eq` of its fields through the type parameter, which the extractor cannot resolve. The
// field `k: Ign<T>` has the type of this crate, so its call can only run `Ign::eq`, whatever other impls of PartialEq there are
// (cmd/rivus/rust_cmp_dispatch_test.go reads the candidates of the call).
struct Ign<T>(T);

impl<T> PartialEq for Ign<T> {
    fn eq(&self, _o: &Ign<T>) -> bool {
        true
    }
}

struct Id {
    id: i64,
}

impl PartialEq for Id {
    fn eq(&self, o: &Id) -> bool {
        self.id == o.id
    }
}

#[derive(PartialEq)]
struct Pair<T> {
    v: T,
    k: Ign<T>,
}

fn main() {
    let a = Pair { v: 1i64, k: Ign(2i64) };
    let b = Pair { v: 1i64, k: Ign(3i64) };
    let _ = a == b;
    let _ = Id { id: 1 } == Id { id: 2 };
}
