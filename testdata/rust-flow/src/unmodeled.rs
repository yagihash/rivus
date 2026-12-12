// What the extractor cannot follow is said (unsupported_construct), so that a flow that goes through it and is lost is not silent: a read of
// another field of a union, and inline assembly (what it does is taken from its operands only).
use crate::{sink, source};

union Bits {
    signed: i64,
    unsigned: u64,
}

// the bits written through one field are read through another
pub fn union_other_field() {
    let w = Bits { signed: source() }; // @source(union-other-field) @miss(unsupported_construct)
    let r = unsafe { w.unsigned };
    sink(r as i64); // @sink(union-other-field)
}

// the control: the other source is not what is read
pub fn union_other_field_clean() {
    let w = Bits { signed: 10 };
    let _u = source();
    let r = unsafe { w.unsigned };
    sink(r as i64); // @sink(none)
}

// the assembly writes a memory that the operand points to: the operand is only read
pub fn asm_writes_through_pointer() {
    let a: i64 = source(); // @source(asm-pointer) @miss(unsupported_construct)
    let mut out: i64 = 0;
    unsafe {
        std::arch::asm!("mov [{p}], {v}", p = in(reg) &mut out, v = in(reg) a, options(nostack));
    }
    sink(out); // @sink(asm-pointer)
}
