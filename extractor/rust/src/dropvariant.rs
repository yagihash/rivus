//! Which blocks the drop glue of an enum or a tuple is drawn in, and which variant an enum held when it was dropped.
//!
//! A `Drop` of a value that is only maybe initialized stands in MIR at every place the compiler may need it: in the cleanup blocks (a panic
//! while the value is alive), and before an assignment that replaces it. The edges of those would be calls that did not run, so the drop of
//! an enum is drawn only in a block of the normal path, and only for the variants it may hold there.

use rustc_public::mir::*;
use rustc_public::ty::*;
use std::collections::{HashMap, HashSet};

/// The blocks that the normal path reaches (every edge but an unwind into a cleanup block).
pub fn normal_blocks(body: &Body) -> HashSet<usize> {
    let mut cleanup = HashSet::new();
    for bb in &body.blocks {
        let unwind = match &bb.terminator.kind {
            TerminatorKind::Drop { unwind, .. }
            | TerminatorKind::Call { unwind, .. }
            | TerminatorKind::Assert { unwind, .. }
            | TerminatorKind::InlineAsm { unwind, .. } => Some(unwind),
            // default-ok: not a syntax kind: the other terminators have no unwind edge
            _ => None,
        };
        if let Some(UnwindAction::Cleanup(t)) = unwind {
            cleanup.insert(*t);
        }
    }
    let mut seen = HashSet::new();
    let mut stack = vec![0usize];
    while let Some(b) = stack.pop() {
        if cleanup.contains(&b) || !seen.insert(b) {
            continue;
        }
        stack.extend(body.blocks[b].terminator.successors());
    }
    seen
}

/// For a block, the blocks of the normal path that lead to it.
pub fn normal_preds(body: &Body, normal: &HashSet<usize>) -> HashMap<usize, Vec<usize>> {
    let mut preds: HashMap<usize, Vec<usize>> = HashMap::new();
    for &b in normal {
        for t in body.blocks[b].terminator.successors() {
            if normal.contains(&t) {
                preds.entry(t).or_default().push(b);
            }
        }
    }
    preds
}

/// A set of variants (bit `i` is the `i`th variant of the enum); `UNKNOWN` is every variant, and the empty set is a value that is not there
/// (moved out).
pub type Mask = u64;
const UNKNOWN: Mask = !0;

/// Whether the set holds the variant at position `pos` of the enum.
pub fn has(m: Mask, pos: usize) -> bool {
    u32::try_from(pos).ok().and_then(|p| m.checked_shr(p)).map_or(true, |x| x & 1 == 1)
}

fn bit(def: &AdtDef, vi: VariantIdx) -> Mask {
    def.variants_iter().position(|v| v.idx() == vi).and_then(|p| 1u64.checked_shl(p as u32)).unwrap_or(UNKNOWN)
}

type State = HashMap<usize, Mask>;

fn moved_whole(op: &Operand, st: &mut State) {
    if let Operand::Move(p) = op {
        if p.projection.is_empty() {
            if let Some(m) = st.get_mut(&p.local) {
                *m = 0;
            }
        }
    }
}

fn statement(st: &mut State, k: &StatementKind) {
    match k {
        StatementKind::Assign(dest, rv) => {
            match rv {
                Rvalue::Use(op, ..) | Rvalue::Cast(_, op, _) | Rvalue::UnaryOp(_, op) => moved_whole(op, st),
                Rvalue::BinaryOp(_, a, b) => {
                    moved_whole(a, st);
                    moved_whole(b, st);
                }
                Rvalue::Aggregate(_, ops) => ops.iter().for_each(|o| moved_whole(o, st)),
                // a mutable borrow lets the variant change through the pointer
                Rvalue::Ref(_, BorrowKind::Mut { .. }, p) | Rvalue::AddressOf(_, p) | Rvalue::Reborrow(_, _, p) if p.projection.is_empty() => {
                    if let Some(m) = st.get_mut(&p.local) {
                        *m = UNKNOWN;
                    }
                }
                // default-ok: not a syntax kind: the other rvalues neither move an enum nor let it change
                _ => {}
            }
            if dest.projection.is_empty() {
                if let Some(m) = st.get_mut(&dest.local) {
                    *m = match rv {
                        Rvalue::Aggregate(AggregateKind::Adt(def, vi, ..), _) => bit(def, *vi),
                        // default-ok: not a syntax kind: any other value is of a variant not known here
                        _ => UNKNOWN,
                    };
                }
            }
        }
        StatementKind::SetDiscriminant { place, .. } if place.projection.is_empty() => {
            if let Some(m) = st.get_mut(&place.local) {
                *m = UNKNOWN;
            }
        }
        // default-ok: not a syntax kind: the other statements do not make or move an enum
        _ => {}
    }
}

fn terminator(st: &mut State, k: &TerminatorKind) {
    match k {
        TerminatorKind::Call { args, destination, .. } => {
            args.iter().for_each(|a| moved_whole(a, st));
            if destination.projection.is_empty() {
                if let Some(m) = st.get_mut(&destination.local) {
                    *m = UNKNOWN;
                }
            }
        }
        TerminatorKind::Drop { place, .. } if place.projection.is_empty() => {
            if let Some(m) = st.get_mut(&place.local) {
                *m = 0;
            }
        }
        // default-ok: not a syntax kind: the other terminators neither make nor move an enum
        _ => {}
    }
}

/// For each block that ends in the `Drop` of a whole enum local, the variants the local may hold there: the union over the paths of the normal
/// path that reach it of what the last write was (the making of a value of a variant, or not known), where a path that moved the value out
/// holds none. Which of the variants it is at run time is a thing of the run, not of this analysis; one that no path can have is left out.
pub fn drop_variants(body: &Body, normal: &HashSet<usize>) -> HashMap<usize, Mask> {
    let mut tracked: State = HashMap::new();
    for &b in normal {
        if let TerminatorKind::Drop { place, .. } = &body.blocks[b].terminator.kind {
            if place.projection.is_empty() {
                if let TyKind::RigidTy(RigidTy::Adt(def, _)) = body.locals()[place.local].ty.kind() {
                    if matches!(def.kind(), AdtKind::Enum) {
                        tracked.insert(place.local, 0);
                    }
                }
            }
        }
    }
    let mut out = HashMap::new();
    if tracked.is_empty() {
        return out;
    }
    // the state at the start of each block: what a parameter or a local that is not written before holds is not known
    let mut entry: HashMap<usize, State> = HashMap::new();
    entry.insert(0, tracked.keys().map(|l| (*l, UNKNOWN)).collect());
    let mut work = vec![0usize];
    let mut visited: HashSet<usize> = HashSet::from([0]);
    while let Some(b) = work.pop() {
        let mut st = entry[&b].clone();
        for s in &body.blocks[b].statements {
            statement(&mut st, &s.kind);
        }
        let term = &body.blocks[b].terminator.kind;
        if let TerminatorKind::Drop { place, .. } = term {
            if let Some(m) = st.get(&place.local).filter(|_| place.projection.is_empty()) {
                out.insert(b, *m);
            }
        }
        let refined = switch_masks(body, b, &tracked);
        terminator(&mut st, term);
        for t in body.blocks[b].terminator.successors() {
            if !normal.contains(&t) {
                continue;
            }
            let mut edge = st.clone();
            if let Some((local, masks)) = &refined {
                if let (Some(m), Some(r)) = (edge.get_mut(local), masks.get(&t)) {
                    *m &= *r;
                }
            }
            let e = entry.entry(t).or_insert_with(|| tracked.keys().map(|l| (*l, 0)).collect());
            let mut changed = visited.insert(t);
            for (l, m) in &edge {
                let old = e[l];
                if old | m != old {
                    e.insert(*l, old | m);
                    changed = true;
                }
            }
            if changed {
                work.push(t);
            }
        }
    }
    out
}

/// A block that ends in a `switchInt` on `discriminant(_e)` of a tracked enum local `_e`, read in the same block: the enum local, and for
/// each target the variants whose discriminant leads to it (a match on an enum is this).
///
/// There is no refinement (`None`: the value may hold any variant, which over-approximates) when a mask cannot say it right:
/// - the enum has more variants than `Mask` has bits: a variant past the last bit would make its target's mask every bit, so `named` would
///   fill and the `otherwise` target would be left with the empty set, and the drop of a variant before the last bit would lose its edge;
/// - a branch value of the `switchInt` is none of the discriminants (a negative discriminant of `#[repr(i8)]` may be written in a width that
///   differs from `discriminant_for_variant`): every mask would be empty for it, and the edge would be dropped without a sound.
fn switch_masks(body: &Body, b: usize, tracked: &State) -> Option<(usize, HashMap<usize, Mask>)> {
    let TerminatorKind::SwitchInt { discr: Operand::Copy(q) | Operand::Move(q), targets } = &body.blocks[b].terminator.kind else { return None };
    if !q.projection.is_empty() {
        return None;
    }
    let mut src = None;
    for st in &body.blocks[b].statements {
        if let StatementKind::Assign(dest, rv) = &st.kind {
            if dest.local == q.local {
                src = match rv {
                    Rvalue::Discriminant(p) if dest.projection.is_empty() && p.projection.is_empty() && tracked.contains_key(&p.local) => Some(p.local),
                    // default-ok: not a syntax kind: the local was written by something that is not the discriminant of a tracked enum
                    _ => None,
                };
            }
        }
    }
    let local = src?;
    let TyKind::RigidTy(RigidTy::Adt(def, _)) = body.locals()[local].ty.kind() else { return None };
    let discrs: Vec<u128> = def.variants_iter().map(|v| def.discriminant_for_variant(v.idx()).val).collect();
    if discrs.len() > Mask::BITS as usize {
        return None;
    }
    let mut masks: HashMap<usize, Mask> = HashMap::new();
    let mut named: Mask = 0;
    for (val, t) in targets.branches() {
        let m = discrs.iter().enumerate().filter(|(_, d)| **d == val).fold(0, |m, (i, _)| m | (1 << i));
        if m == 0 {
            return None;
        }
        *masks.entry(t).or_default() |= m;
        named |= m;
    }
    *masks.entry(targets.otherwise()).or_default() |= !named;
    Some((local, masks))
}
