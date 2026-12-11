// Types declared inside methods of different impls, with one name (`Gd`) and an `impl Drop`: each method drops its own `Gd`, so the call that ends the life
// of the value is the `drop` of that type and no other. Alpha, Beta and Gamma have a generic one; Delta has one that is not generic, in the same file
// (cmd/rivus/rust_drop_local_test.go reads the callee of each drop).
trait Runner {
    fn run(&self, n: i64);
}

struct Alpha;
struct Beta;
struct Gamma;
struct Delta;

impl Runner for Alpha {
    fn run(&self, n: i64) {
        struct Gd<T: Copy>(T);
        impl<T: Copy> Drop for Gd<T> {
            fn drop(&mut self) {
                let _ = self.0;
            }
        }
        let _g = Gd(n);
    }
}

impl Runner for Beta {
    fn run(&self, n: i64) {
        struct Gd<T: Copy>(T);
        impl<T: Copy> Drop for Gd<T> {
            fn drop(&mut self) {
                let _ = self.0;
            }
        }
        let _g = Gd(n);
    }
}

impl Runner for Gamma {
    fn run(&self, n: i64) {
        struct Gd<T: Copy>(T);
        impl<T: Copy> Drop for Gd<T> {
            fn drop(&mut self) {
                let _ = self.0;
            }
        }
        let _g = Gd(n);
    }
}

impl Runner for Delta {
    fn run(&self, n: i64) {
        struct Gd(i64);
        impl Drop for Gd {
            fn drop(&mut self) {
                let _ = self.0;
            }
        }
        let _g = Gd(n);
    }
}

fn main() {
    let rs: [&dyn Runner; 4] = [&Alpha, &Beta, &Gamma, &Delta];
    for r in rs {
        r.run(1);
    }
}
