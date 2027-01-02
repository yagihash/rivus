// A closure that captures a value: its environment makes sg.Program.HasEnv true for the whole run.
fn main() {
    let a = String::from("a");
    let g = move || a.clone();
    let _ = g();
}
