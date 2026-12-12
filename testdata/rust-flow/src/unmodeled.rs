// What the extractor follows only in part: the fields of a union are one slot (the bits written through one are read through another), and
// inline assembly stores what it computes from its inputs where a pointer input points (it also says unsupported_construct: what else it
// reads and writes is taken from its operands only).
use crate::{sink, source};

union Bits {
    signed: i64,
    unsigned: u64,
}

// the bits written through one field are read through another
pub fn union_other_field() {
    let w = Bits { signed: source() }; // @source(union-other-field)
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

#[derive(Clone, Copy)]
struct Pair {
    x: i64,
    y: i64,
}

union PairBits {
    a: Pair,
    b: Pair,
}

// the fields of the struct in a union field: `u.a.x` is written and `u.b.y` is read. A known miss: the slot of the union
// is one for its direct fields only, the fields of a struct inside it are still apart, and the extractor says so (unsupported_construct)
pub fn union_struct_field() {
    let mut u = PairBits { a: Pair { x: 0, y: 0 } };
    let s = source(); // @source(union-struct-field) @miss(unsupported_construct)
    unsafe {
        u.a.x = s;
    }
    let r = unsafe { u.b.y };
    sink(r); // @sink(union-struct-field)
}

// the assembly writes a memory that the operand points to: the operand is only read
pub fn asm_writes_through_pointer() {
    let a: i64 = source(); // @source(asm-pointer)
    let mut out: i64 = 0;
    unsafe {
        std::arch::asm!("mov [{p}], {v}", p = in(reg) &mut out, v = in(reg) a, options(nostack));
    }
    sink(out); // @sink(asm-pointer)
}
