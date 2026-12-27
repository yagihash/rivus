//! A crate outside the project, so a dependency: its body returns b and loses a; the row of rules.yaml says the opposite.

pub fn direct(_a: String, b: String) -> String {
    b
}
