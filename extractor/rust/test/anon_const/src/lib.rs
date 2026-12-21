// What a macro such as pin_project_lite's `pin_project!` writes: an unnamed const with a function in it, more than once in a module.
const _: () = {
    fn check() -> u32 {
        1
    }
};

const _: () = {
    fn check() -> u32 {
        2
    }
};

// Two statics of one name in two blocks of one function.
pub fn blocks(a: bool) -> u32 {
    if a {
        static META: u32 = 3;
        META
    } else {
        static META: u32 = 4;
        META
    }
}
