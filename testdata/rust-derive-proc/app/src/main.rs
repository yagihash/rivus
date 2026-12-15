use describe_derive::Describe;

struct Id(i32);

impl Id {
    fn name(&self) -> String {
        format!("id{}", self.0)
    }
}

impl std::fmt::Debug for Id {
    fn fmt(&self, f: &mut std::fmt::Formatter) -> std::fmt::Result {
        f.write_str("Id")
    }
}

#[derive(Describe)]
struct Pair {
    first: Id,
    second: Id,
}

#[derive(Debug)]
struct Wrap {
    inner: Id,
}

fn main() {
    let p = Pair { first: Id(1), second: Id(2) };
    println!("{}", p.describe());
    println!("{:?}", Wrap { inner: Id(3) });
}
