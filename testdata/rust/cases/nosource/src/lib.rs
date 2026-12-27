pub struct Req {
    q: String,
}

impl Req {
    pub fn value(&self) -> String {
        self.q.clone()
    }
}

pub fn sink(_s: String) {}

pub fn receiver(r: Req) {
    sink(r.value());
}

pub fn argument(r: Req) {
    sink(r.q);
}

pub fn plain(s: String) -> String {
    s
}

pub fn run() {
    sink(plain(String::new()));
}
