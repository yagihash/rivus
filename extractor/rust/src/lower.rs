//! Lowering of a MIR body (rustc_public) to the neutral IR.
//!
//! MIR is a control flow graph of blocks over mutable locals, the form the IR
//! has. What is decided here:
//!  - a local whose address is taken (`&x`) lives in a cell (`alloc`, `load`,
//!    `store`); the other locals are IR locals;
//!  - a place with a projection is read and written through `field_load`,
//!    `field_store`, `index_*`, `load` and `store`; `(*p).f` is one access;
//!  - an enum variant's field is named `Variant.field`, a tuple's `0`, `1`...;
//!  - unwinding (cleanup blocks, `Drop`, `Assert`) is not drawn: a panic is
//!    not a flow inside the function;
//!  - the call of a closure is resolved by its type, and its tuple of
//!    arguments is taken apart.

use crate::irjson::{Block, Func, Local, Pos, Texts};
use rustc_public::mir::mono::{Instance, InstanceKind};
use rustc_public::mir::*;
use rustc_public::ty::*;
use rustc_public::CrateDef;
use serde_json::{json, Map, Value};
use std::collections::{HashMap, HashSet};
use std::rc::Rc;

/// What lowering needs of the whole crate.
pub struct Ctx<'tcx> {
    pub root: String,
    pub files: HashMap<String, Rc<Vec<String>>>,
    pub texts: Texts,
    /// The names of the items that have a body here.
    pub bodies: HashSet<String>,
    /// The closures of the crate, with the types of their arguments (the closure
    /// itself is not one of them): what a call through Fn::call may reach.
    pub closures: HashMap<String, Vec<String>>,
    /// The traits of the crate, by name: whether the source says the trait is private to its crate (no `pub`).
    /// A method of a trait (a default body) is as visible as the trait: it has no `pub` of its own.
    pub traits: HashMap<String, bool>,
    /// The functions that a promoted constant names, by the item that holds it and its number (`&helper`,
    /// `&[helper as fn(..)]`): a constant is lowered to a `nil`, and the functions in it are used as values all the same.
    pub promoted: HashMap<(String, u32), Vec<String>>,
    /// The trait (the crate and the path where it is defined, `traitdef.rs`) that a method called through a trait belongs to: the
    /// mark `by_trait_def` of the call. `None` when it cannot be told (the call then has no mark: the names of the traits are compared).
    pub callee_trait: Box<dyn Fn(rustc_public::ty::FnDef) -> Option<String> + 'tcx>,
    /// Where the macro that wrote a span was invoked (`None` when a macro did not write it): see `callsite.rs`.
    pub callsite: Box<dyn Fn(&Span) -> Option<Span> + 'tcx>,
    /// Where a macro of the project that collapses its debug information was invoked, for a call that it wrote inside the body `.1`: see `callsite.rs`.
    pub collapsed: Box<dyn Fn(&Span, &Span) -> Option<Span> + 'tcx>,
    /// Where the derive that wrote a span was written (`None` when no derive wrote it): see `callsite.rs`.
    pub derive_site: Box<dyn Fn(&Span) -> Option<Span> + 'tcx>,
    /// The impls of the formatting traits of the crate, by the trait and the head of the type (the smallest name when several share
    /// it), made once: `fmt_impl_of_type` is asked for every argument of every formatting macro.
    fmt_heads: std::cell::OnceCell<HashMap<(String, String), String>>,
}

impl<'tcx> Ctx<'tcx> {
    pub fn new(root: String, bodies: HashSet<String>) -> Ctx<'tcx> {
        Ctx { callee_trait: Box::new(|_| None), callsite: Box::new(|_| None), collapsed: Box::new(|_, _| None), derive_site: Box::new(|_| None), root, files: HashMap::new(), texts: Texts::default(), bodies, closures: HashMap::new(), traits: HashMap::new(), promoted: HashMap::new(), fmt_heads: Default::default() }
    }

    fn lines(&mut self, path: &str) -> Rc<Vec<String>> {
        if !self.files.contains_key(path) {
            let text = std::fs::read_to_string(path).unwrap_or_default();
            self.files.insert(path.to_string(), Rc::new(text.lines().map(|l| l.to_string()).collect()));
        }
        self.files[path].clone()
    }

    /// The position of a call that a macro makes to the code of the project. A macro of another crate (`assert_eq!` calls the `eq` and
    /// the `fmt` of a derive, `dbg!` the `fmt`) has the span of its own body, in a file of the toolchain (a path outside the root), where
    /// the project does not call anything: the call is at the invocation. A macro of the project that says
    /// `#[collapse_debuginfo(yes)]` has the span in the project, and the program says the call was made at the invocation too
    /// (`collapsed_callsite`). A macro without the attribute keeps the line of its own body, in the same crate or in another crate of
    /// the workspace. `pos` when no macro wrote the span. `body` is the span of the function that makes the call.
    pub fn callsite_pos(&mut self, pos: &Pos, span: &Span, body: &Span) -> Pos {
        if pos.is_none() {
            return pos.clone();
        }
        let outside = std::path::Path::new(&pos.file).is_absolute();
        let at = if outside { (self.callsite)(span) } else { (self.collapsed)(span, body) };
        match at {
            Some(call) => {
                let p = self.pos(&call);
                if p.is_none() || std::path::Path::new(&p.file).is_absolute() { pos.clone() } else { p }
            }
            // default-ok: not a syntax kind: no macro wrote the span, the call is where it is
            None => pos.clone(),
        }
    }

    /// The position of a span, and the texts the core will ask for.
    pub fn pos(&mut self, span: &Span) -> Pos {
        let file = span.get_filename().to_string();
        if file.is_empty() {
            return Pos::none();
        }
        let li = span.get_lines();
        let rel = match std::path::Path::new(&file).strip_prefix(&self.root) {
            Ok(r) => r.to_string_lossy().to_string(),
            Err(_) => file.clone(),
        };
        let p = Pos { file: rel, line: li.start_line, col: li.start_col };
        let lines = self.lines(&file);
        self.texts.add("snippet", &p, snippet(&lines, li.start_line, li.end_line));
        self.texts.add("cond", &p, cond_of(&lines, li.start_line));
        p
    }

    /// The position of a function: where its span starts, unless the qualifiers (`extern "C"`, `unsafe`) are on lines of their own above
    /// the `fn` keyword. It is then the line of `fn`, the line the name is on, which is where a caller of the function is told to find it
    /// (the same line as for a function whose qualifiers are on the line of `fn`).
    pub fn fn_pos(&mut self, span: &Span) -> Pos {
        let p = self.pos(span);
        let li = span.get_lines();
        let lines = self.lines(&span.get_filename().to_string());
        match fn_keyword_after_qualifiers(&lines, li.start_line, li.start_col, li.end_line) {
            Some((line, col)) if line > li.start_line => {
                let q = Pos { file: p.file, line, col };
                self.texts.add("snippet", &q, snippet(&lines, line, li.end_line));
                self.texts.add("cond", &q, cond_of(&lines, line));
                q
            }
            // default-ok: not a syntax kind: the function starts on the line of `fn`, the place of the span stays
            _ => p,
        }
    }

    /// Where the name of the method called last in the text of the span stands (`.name(` or `.name::<T>(` outside any bracket), if the
    /// text says so.
    pub fn method_name_pos(&mut self, span: &Span, name: &str) -> Option<Pos> {
        let file = span.get_filename().to_string();
        if file.is_empty() || name.is_empty() {
            return None;
        }
        let li = span.get_lines();
        let lines = self.lines(&file);
        let (line, col) = last_method_name(&lines, li.start_line, li.start_col, li.end_line, li.end_col, name)?;
        let mut p = self.pos(span);
        p.line = line;
        p.col = col;
        let q_lines = lines.clone();
        self.texts.add("snippet", &p, snippet(&q_lines, line, li.end_line));
        self.texts.add("cond", &p, cond_of(&q_lines, line));
        Some(p)
    }

    /// Whether the source of an item says it is private to its crate: the text at its span starts with
    /// `fn <its name>` (after `async`, `const`, `unsafe`), with no `pub`. Anything that is not seen to be so
    /// (a macro writes the item, no source) is not private: the case where the callers are all in the crate
    /// is the one that is shown, not assumed.
    pub fn item_is_private(&mut self, span: &Span, name: &str) -> bool {
        let file = span.get_filename().to_string();
        if file.is_empty() {
            return false;
        }
        let li = span.get_lines();
        let lines = self.lines(&file);
        if li.start_line == 0 || li.start_line > lines.len() {
            return false;
        }
        let text: String = lines[li.start_line - 1].chars().skip(li.start_col.saturating_sub(1)).collect();
        let mut words = text.split_whitespace().peekable();
        while matches!(words.peek(), Some(&"async") | Some(&"const") | Some(&"unsafe") | Some(&"default")) {
            words.next();
        }
        if words.next() != Some("fn") {
            return false;
        }
        let ident: String = words.next().unwrap_or("").chars().take_while(|c| c.is_alphanumeric() || *c == '_').collect();
        let last = name.rsplit("::").next().unwrap_or(name);
        if ident.is_empty() || ident != last {
            return false;
        }
        // a method of a trait has no `pub` in front of it, whatever the trait is: it is private when the trait is
        if let Some((parent, _)) = name.rsplit_once("::") {
            if let Some(trait_private) = self.traits.get(parent) {
                return *trait_private;
            }
        }
        true
    }

    /// Whether the source of a trait says it is private to its crate: the text at its span starts with `trait`
    /// (after `unsafe`, `auto`), with no `pub`. What is not seen to be so is not private.
    pub fn trait_is_private(&mut self, span: &Span) -> bool {
        let file = span.get_filename().to_string();
        if file.is_empty() {
            return false;
        }
        let li = span.get_lines();
        let lines = self.lines(&file);
        if li.start_line == 0 || li.start_line > lines.len() {
            return false;
        }
        let text: String = lines[li.start_line - 1].chars().skip(li.start_col.saturating_sub(1)).collect();
        let mut words = text.split_whitespace().peekable();
        while matches!(words.peek(), Some(&"unsafe") | Some(&"auto")) {
            words.next();
        }
        words.next() == Some("trait")
    }

    pub fn expr_text(&mut self, span: &Span) -> String {
        let file = span.get_filename().to_string();
        let li = span.get_lines();
        let lines = self.lines(&file);
        span_text(&lines, li.start_line, li.start_col, li.end_line, li.end_col)
    }
}

/// The place of the `fn` keyword of a function whose span starts at (`sl`, `sc`): nothing but qualifiers (`pub`, `pub(crate)`, `extern`, the
/// ABI string, `unsafe`, `const`, `async`, `default`) in front of it, within the first lines of the span. `None` for anything else (a
/// constant, a static, a block with a function in it).
fn fn_keyword_after_qualifiers(lines: &[String], sl: usize, sc: usize, el: usize) -> Option<(usize, usize)> {
    if sl == 0 || sl > lines.len() {
        return None;
    }
    let mut in_front = String::new();
    for l in sl..=el.min(sl + 7).min(lines.len()) {
        let text: Vec<char> = lines[l - 1].chars().collect();
        let from = if l == sl { sc.saturating_sub(1).min(text.len()) } else { 0 };
        let mut i = from;
        while i < text.len() {
            let word_start = i == 0 || !(text[i - 1].is_alphanumeric() || text[i - 1] == '_');
            if word_start && text[i] == 'f' && text.get(i + 1) == Some(&'n') && text.get(i + 2).is_none_or(|c| c.is_whitespace()) {
                let qualifiers_only = in_front.split_whitespace().all(|w| matches!(w, "pub" | "extern" | "unsafe" | "const" | "async" | "default") || w.starts_with("pub(") || w.starts_with('"'));
                return if qualifiers_only { Some((l, i + 1)) } else { None };
            }
            in_front.push(text[i]);
            i += 1;
        }
        in_front.push(' ');
    }
    None
}

/// The place (line, column) of the name of the method that the text of a span calls last: `.name` followed by `(` or `::<`, at the depth of the
/// span itself (not inside a bracket or a string). `None` when the text has no such call.
fn last_method_name(lines: &[String], sl: usize, sc: usize, el: usize, ec: usize, name: &str) -> Option<(usize, usize)> {
    if sl == 0 || sl > lines.len() || el > lines.len() || el < sl {
        return None;
    }
    let want: Vec<char> = name.chars().collect();
    let mut depth = 0i32;
    let mut found = None;
    let mut in_str = false;
    for l in sl..=el {
        let text: Vec<char> = lines[l - 1].chars().collect();
        let from = if l == sl { sc.saturating_sub(1).min(text.len()) } else { 0 };
        let to = if l == el { ec.saturating_sub(1).min(text.len()) } else { text.len() };
        let mut i = from;
        while i < to {
            let c = text[i];
            if in_str {
                if c == '\\' {
                    i += 1;
                } else if c == '"' {
                    in_str = false;
                }
            } else {
                match c {
                    '"' => in_str = true,
                    '/' if text.get(i + 1) == Some(&'/') => break,
                    '(' | '[' | '{' => depth += 1,
                    ')' | ']' | '}' => depth -= 1,
                    '.' if depth == 0 && text[i + 1..to.min(text.len())].starts_with(&want) => {
                        let after = i + 1 + want.len();
                        let rest: String = text[after.min(text.len())..to.min(text.len())].iter().collect();
                        if rest.starts_with('(') || rest.starts_with("::<") {
                            found = Some((l, i + 2));
                        }
                    }
                    // default-ok: not a syntax kind: any other character does not change the depth or the string state
                    _ => {}
                }
            }
            i += 1;
        }
    }
    found
}

fn snippet(lines: &[String], start: usize, end: usize) -> String {
    if start == 0 || start > lines.len() {
        return String::new();
    }
    let last = end.min(start + 11).min(lines.len());
    let chosen: Vec<&str> = lines[start - 1..last].iter().map(|s| s.as_str()).collect();
    let indent = chosen.iter().filter(|l| !l.trim().is_empty()).map(|l| l.len() - l.trim_start().len()).min().unwrap_or(0);
    // `get` and not `[indent..]`: the line may have a character that is wider than the indent in
    // front (a full-width space), where the byte `indent` is not a boundary
    chosen.iter().map(|l| l.get(indent..).map(|r| r.trim_end()).unwrap_or_else(|| l.trim())).collect::<Vec<_>>().join("\n")
}

/// The condition of an `if` or a `while` that starts on the line, if any.
fn cond_of(lines: &[String], line: usize) -> String {
    if line == 0 || line > lines.len() {
        return String::new();
    }
    let l = lines[line - 1].trim();
    for kw in ["if let ", "if ", "while let ", "while ", "} else if "] {
        if let Some(rest) = l.strip_prefix(kw).or_else(|| l.find(kw).map(|i| &l[i + kw.len()..])) {
            let rest = rest.trim_end_matches('{').trim();
            return rest.to_string();
        }
    }
    String::new()
}

/// Where the function that begins at `start` ends: just past the span of its body. The span of the item does not say it, as it
/// stops at the signature. None for a function with no place, or whose body is written in another file or above its start (a
/// macro wrote it).
fn end_pos(start: &Pos, item: &Span, body: &Span) -> Pos {
    let li = body.get_lines();
    if start.is_none() || body.get_filename() != item.get_filename() || li.end_line < start.line {
        return Pos::none();
    }
    Pos { file: start.file.clone(), line: li.end_line, col: li.end_col }
}

fn span_text(lines: &[String], sl: usize, sc: usize, el: usize, ec: usize) -> String {
    if sl == 0 || sl > lines.len() || el > lines.len() {
        return String::new();
    }
    let mut out = String::new();
    for l in sl..=el {
        let text: Vec<char> = lines[l - 1].chars().collect();
        let from = if l == sl { sc.saturating_sub(1).min(text.len()) } else { 0 };
        let to = if l == el { ec.saturating_sub(1).min(text.len()) } else { text.len() };
        if from < to {
            out.extend(&text[from..to]);
        }
        out.push(' ');
    }
    out.split_whitespace().collect::<Vec<_>>().join(" ")
}

/// How the engine sees a type.
fn class_of(ty: &Ty) -> &'static str {
    match ty.kind() {
        TyKind::RigidTy(r) => match r {
            RigidTy::Bool => "bool",
            RigidTy::Int(_) | RigidTy::Uint(_) | RigidTy::Float(_) | RigidTy::Char => "number",
            RigidTy::Str => "string",
            RigidTy::Ref(_, _, _) | RigidTy::RawPtr(_, _) => "pointer",
            RigidTy::Array(_, _) | RigidTy::Slice(_) => "container",
            RigidTy::Tuple(_) => "struct",
            RigidTy::FnDef(_, _) | RigidTy::FnPtr(_) | RigidTy::Closure(_, _) => "func",
            RigidTy::Adt(def, _) => match def.name().as_str() {
                "std::string::String" | "alloc::string::String" => "string",
                "std::vec::Vec" | "alloc::vec::Vec" | "std::collections::HashMap" | "std::collections::hash::map::HashMap"
                | "std::collections::HashSet" | "std::collections::hash::set::HashSet" | "std::collections::VecDeque"
                | "std::collections::BTreeMap" | "std::collections::BTreeSet" | "alloc::collections::vec_deque::VecDeque" => "container",
                "std::boxed::Box" | "alloc::boxed::Box" | "std::rc::Rc" | "std::sync::Arc" | "alloc::rc::Rc" | "alloc::sync::Arc" => "pointer",
                // default-ok: not a syntax kind: the class of a type: what the rules do not ask about is `other`
                _ => "struct",
            },
            // default-ok: not a syntax kind: the class of a type: what the rules do not ask about is `other`
            _ => "other",
        },
        // default-ok: not a syntax kind: the class of a type: what the rules do not ask about is `other`
        _ => "other",
    }
}

/// The symbol of a function as the rules write it: the path, without the
/// generic parameters of its impl (`Option::<T>::unwrap` is `Option::unwrap`).
fn clean_symbol(name: &str) -> String {
    if name.starts_with('<') {
        return name.to_string();
    }
    // core and alloc are the parts of std that std re-exports: rules say std
    let name = if let Some(r) = name.strip_prefix("core::").or_else(|| name.strip_prefix("alloc::")) { format!("std::{}", r) } else { name.to_string() };
    let name = name.as_str();
    let mut out = String::new();
    let b: Vec<char> = name.chars().collect();
    let mut i = 0;
    while i < b.len() {
        if i + 2 < b.len() && b[i] == ':' && b[i + 1] == ':' && b[i + 2] == '<' {
            let mut depth = 0;
            let mut j = i + 2;
            while j < b.len() {
                match b[j] {
                    '<' => depth += 1,
                    '>' => {
                        depth -= 1;
                        if depth == 0 {
                            break;
                        }
                    }
                    // default-ok: not a syntax kind: a scan of the characters of a symbol
                    _ => {}
                }
                j += 1;
            }
            // the "::" that follows the generics goes with them
            i = j + 1;
            if i + 1 < b.len() && b[i] == ':' && b[i + 1] == ':' {
                out.push_str("::");
                i += 2;
            }
            continue;
        }
        out.push(b[i]);
        i += 1;
    }
    out
}

/// The receiver in the name of the resolved instance of `IntoIterator::into_iter`: `<RECEIVER as TRAIT>::into_iter`, or, for
/// the impls of the standard library that name the impl block (`&mut [T]`, `&mut [T; N]`),
/// `path::<impl std::iter::IntoIterator for RECEIVER>::into_iter`.
fn into_iter_receiver(func: &str) -> Option<&str> {
    const IMPL: &str = "<impl std::iter::IntoIterator for ";
    if let Some(at) = func.find(IMPL) {
        let rest = &func[at + IMPL.len()..];
        return rest.strip_suffix(">::into_iter").map(str::trim);
    }
    let inner = func.strip_prefix('<')?;
    // the " as " that is not inside the angle brackets of the receiver
    let mut depth = 0i32;
    let bytes = inner.as_bytes();
    for i in 0..bytes.len() {
        if bytes[i] == b'<' {
            depth += 1;
        } else if bytes[i] == b'>' {
            depth -= 1;
        }
        if depth == 0 && inner[i..].starts_with(" as ") {
            return Some(inner[..i].trim());
        }
    }
    None
}

/// The symbol of a call of `IntoIterator::into_iter` whose receiver is a `&mut` reference or a type named `...Mut`
/// (`IterMut`, `ValuesMut`): `<&mut std::vec::Vec as std::iter::IntoIterator>::into_iter`. The generic arguments and
/// the lifetimes of the receiver are left out. Any other receiver (a shared reference, a value) keeps the path of the
/// trait, and so does every other method. `func` is the name of the resolved
/// instance, `<RECEIVER as TRAIT>::into_iter`.
fn typed_symbol(func: &str, def_name: &str) -> Option<String> {
    // the clone of an `Arc` or an `Rc` is the same storage (the models say it of these two and not of every `Clone::clone`)
    if def_name == "std::clone::Clone::clone" {
        let recv = match func.find(" for ") {
            Some(at) if func.contains("::<impl ") => func[at + 5..].strip_suffix(">::clone").map(str::trim),
            // default-ok: not syntax: a name that is not an impl block is `<RECEIVER as TRAIT>::clone`
            _ => into_iter_receiver(func),
        }?;
        let base = recv.split('<').next().unwrap_or("").trim();
        return match base {
            "std::sync::Arc" | "alloc::sync::Arc" | "Arc" => Some("std::sync::Arc::clone".to_string()),
            "std::rc::Rc" | "alloc::rc::Rc" | "Rc" => Some("std::rc::Rc::clone".to_string()),
            // default-ok: not syntax: any other type keeps the trait's symbol, and the model of `Clone::clone` says what it does
            _ => None,
        };
    }
    if def_name != "std::iter::IntoIterator::into_iter" {
        return None;
    }
    let recv = into_iter_receiver(func)?;
    let mut text = recv;
    let by_mut_ref = if let Some(r) = text.strip_prefix('&') {
        // `&'a mut T`: the lifetime goes
        let r = r.trim_start();
        let r = if r.starts_with('\'') { r.split_once(' ').map(|x| x.1).unwrap_or("") } else { r };
        match r.strip_prefix("mut ") {
            Some(t) => {
                text = t.trim();
                true
            }
            None => return None,
        }
    } else {
        false
    };
    let shown = if text.starts_with('[') {
        if text.contains(';') { "[_; _]".to_string() } else { "[_]".to_string() }
    } else {
        let mut out = String::new();
        let mut depth = 0i32;
        for c in text.chars() {
            if c == '<' {
                depth += 1;
            } else if c == '>' {
                depth -= 1;
            } else if depth == 0 {
                out.push(c);
            }
        }
        clean_symbol(&out)
    };
    let last = shown.rsplit("::").next().unwrap_or("");
    if !by_mut_ref && !(last.len() > 3 && last.ends_with("Mut")) {
        return None;
    }
    let prefix = if by_mut_ref { "&mut " } else { "" };
    Some(format!("<{}{} as std::iter::IntoIterator>::into_iter", prefix, shown))
}

/// A type whose fields are the machinery of a pointer, not data.
fn is_smart_pointer(ty: &Ty) -> bool {
    if let TyKind::RigidTy(RigidTy::Adt(def, _)) = ty.kind() {
        let name = def.name();
        let last = name.rsplit("::").next().unwrap_or("");
        return matches!(last, "Box" | "BoxRaw" | "Unique" | "NonNull" | "Rc" | "Arc");
    }
    false
}

/// Whether a write to the place `p` of a local of type `ty` stores into a struct (or tuple) that a field of the local holds by value, with
/// nothing but fields between them (`o.inner.a = x`, `(t.0).1 = x`): the walk to it must not copy the struct that the field holds.
fn writes_into_inner_aggregate(p: &Place, ty: Ty) -> bool {
    let n = p.projection.len();
    if n < 2 {
        return false;
    }
    let mut ty = ty;
    let mut fields = 0;
    for e in &p.projection[..n - 1] {
        match e {
            ProjectionElem::Field(_, fty) => {
                if is_smart_pointer(&ty) || !is_value_aggregate(&ty) {
                    return false;
                }
                ty = *fty;
                fields += 1;
            }
            ProjectionElem::Downcast(_) => {}
            // default-ok: not a syntax kind: a step that is not a field (a dereference, an index) leaves the value held in the local
            _ => return false,
        }
    }
    fields > 0 && is_value_aggregate(&ty) && !is_smart_pointer(&ty)
}

/// The locals that a place of the body reaches through two or more fields of values and then a pointer: the walk ends at a pointer-like
/// field (a `Box`, a reference, a raw pointer) or goes on through a dereference. `writes_into_inner_aggregate` does not see these: it
/// looks at the place that is written only, and stops at a `Box`.
fn field_chains_to_pointer(body: &Body) -> HashSet<usize> {
    use rustc_public::mir::visit::{Location, MirVisitor, PlaceContext};
    struct V<'a> {
        body: &'a Body,
        found: HashSet<usize>,
    }
    impl MirVisitor for V<'_> {
        fn visit_place(&mut self, place: &Place, ptx: PlaceContext, loc: Location) {
            let mut ty = self.body.locals()[place.local].ty;
            let mut fields = 0;
            let mut hit = false;
            for e in &place.projection {
                match e {
                    ProjectionElem::Field(_, fty) => {
                        if is_smart_pointer(&ty) || !is_value_aggregate(&ty) {
                            break;
                        }
                        ty = *fty;
                        fields += 1;
                    }
                    ProjectionElem::Downcast(_) => {}
                    ProjectionElem::Deref => {
                        hit = fields >= 2;
                        break;
                    }
                    // default-ok: not a syntax kind: an index or a subslice leaves the value held in the local
                    _ => break,
                }
                hit = fields >= 2 && (is_smart_pointer(&ty) || matches!(ty.kind(), TyKind::RigidTy(RigidTy::Ref(..)) | TyKind::RigidTy(RigidTy::RawPtr(..))));
            }
            if hit {
                self.found.insert(place.local);
            }
            self.super_place(place, ptx, loc);
        }
    }
    let mut v = V { body, found: HashSet::new() };
    v.visit_body(body);
    v.found
}

/// A struct, an enum or a tuple (not a union, not a closure): a value that holds its fields.
fn is_value_aggregate(ty: &Ty) -> bool {
    match ty.kind() {
        TyKind::RigidTy(RigidTy::Adt(def, _)) => !matches!(def.kind(), AdtKind::Union),
        TyKind::RigidTy(RigidTy::Tuple(_)) => true,
        // default-ok: not a syntax kind: the other types do not hold fields by value
        _ => false,
    }
}

/// How many references a type is: `&&P` is 2.
fn ref_depth(ty: &Ty) -> usize {
    let (mut t, mut n) = (*ty, 0);
    while let TyKind::RigidTy(RigidTy::Ref(_, inner, _)) = t.kind() {
        t = inner;
        n += 1;
    }
    n
}

/// The identity of a type for the IR: the path of a struct or an enum without
/// its type arguments, `&` and `*` kept: `axum::extract::Query<P>` is
/// `axum::extract::Query`, the type a rule names.
pub fn type_id(ty: &Ty) -> String {
    match ty.kind() {
        TyKind::RigidTy(RigidTy::Adt(def, _)) => clean_symbol(&crate::names::def_name(&def)),
        TyKind::RigidTy(RigidTy::Ref(_, t, m)) => format!("&{}{}", if matches!(m, Mutability::Mut) { "mut " } else { "" }, type_id(&t)),
        TyKind::RigidTy(RigidTy::RawPtr(t, _)) => format!("*{}", type_id(&t)),
        // default-ok: not a syntax kind: the name of a type: a type that is not listed is written as the compiler prints it
        _ => format!("{}", ty),
    }
}

/// The type of an argument of a closure, for choosing the closures a call through a function value can
/// reach: the same text as `type_id`, and empty (any type) when it has a type parameter, an alias or a
/// placeholder in it (the types the call has are those of the code written once for every `T`).
pub fn closure_key(ty: &Ty) -> String {
    match ty.kind() {
        TyKind::Param(_) | TyKind::Alias(..) | TyKind::Bound(..) => String::new(),
        TyKind::RigidTy(RigidTy::Ref(_, t, m)) => {
            let k = closure_key(&t);
            if k.is_empty() {
                k
            } else {
                format!("&{}{}", if matches!(m, Mutability::Mut) { "mut " } else { "" }, k)
            }
        }
        TyKind::RigidTy(RigidTy::RawPtr(t, _)) => {
            let k = closure_key(&t);
            if k.is_empty() {
                k
            } else {
                format!("*{}", k)
            }
        }
        TyKind::RigidTy(RigidTy::Slice(t)) | TyKind::RigidTy(RigidTy::Array(t, _)) => {
            if closure_key(&t).is_empty() {
                String::new()
            } else {
                type_id(ty)
            }
        }
        TyKind::RigidTy(RigidTy::Tuple(ts)) => {
            if ts.iter().any(|t| closure_key(t).is_empty()) {
                String::new()
            } else {
                type_id(ty)
            }
        }
        // default-ok: not a syntax kind: the key of a closure type: the other types are named as a type
        _ => type_id(ty),
    }
}

fn bin_op(op: &BinOp) -> &'static str {
    match op {
        BinOp::Add | BinOp::AddUnchecked | BinOp::Offset => "+",
        BinOp::Sub | BinOp::SubUnchecked => "-",
        BinOp::Mul | BinOp::MulUnchecked => "*",
        BinOp::Div => "/",
        BinOp::Rem => "%",
        BinOp::BitXor => "^",
        BinOp::BitAnd => "&",
        BinOp::BitOr => "|",
        BinOp::Shl | BinOp::ShlUnchecked => "<<",
        BinOp::Shr | BinOp::ShrUnchecked => ">>",
        BinOp::Eq => "==",
        BinOp::Lt => "<",
        BinOp::Le => "<=",
        BinOp::Ne => "!=",
        BinOp::Ge => ">=",
        BinOp::Gt => ">",
        BinOp::Cmp => "cmp",
    }
}

/// Where a place is while it is walked: at an address (a pointer to it), or
/// as a value.
#[derive(Clone, Copy)]
enum Cur {
    Ptr(usize),
    Val(usize),
}

struct Walk {
    cur: Cur,
    ty: Ty,
    variant: Option<VariantIdx>,
    /// The place is stored in memory by value (a local that has a cell, a field of one): an
    /// array there is held as a pointer to its elements, which is one step further than the
    /// place. After a dereference it is the pointer to the elements that is walked.
    by_value: bool,
}

pub struct Lower<'a, 'tcx> {
    pub cx: &'a mut Ctx<'tcx>,
    body: &'a Body,
    f: Func,
    cur: usize,
    var: Vec<usize>,
    cells: HashSet<usize>,
    span: Span,
    /// For a block that only one edge reaches, and that edge is a branch on a `bool` local: the local and the value it has in the block
    /// (see `bool_guards`).
    guards: HashMap<usize, (usize, bool)>,
    /// The locals assigned so far in the block that is lowered: a guard that was written in it is not the value of the edge any more.
    block_writes: HashSet<usize>,
    /// For a local that holds the discriminant of a local enum that has a cell (`_3 = discriminant(_1)`): that enum local (see `variant_kills`).
    discr_of: HashMap<usize, usize>,
    /// The locals that hold a constant `usize` and are assigned once in the body (the index of `a[1]` is `_5 = const 1_usize`): the
    /// constant (see `const_index_locals`).
    const_idx: HashMap<usize, u64>,
    /// Whether the elements of an array have a cell of their own in this body: not when it slices an array (`[a, rest @ ..]`), because the
    /// slice is read as the array (the projection is not lowered) and its element 0 is not the element 0 of the array.
    fixed_elems: bool,
    /// The blocks of the normal path (see `dropvariant`).
    normal: HashSet<usize>,
    /// For a block that ends in the `Drop` of a whole enum local: the variants it may hold there (see `dropvariant::drop_variants`).
    drop_variants: HashMap<usize, crate::dropvariant::Mask>,
}

impl<'a, 'tcx> Lower<'a, 'tcx> {
    pub fn lower(cx: &'a mut Ctx<'tcx>, id: String, body: &'a Body, item_span: Span) -> Func {
        let pos = if is_closure_body(body) { cx.pos(&item_span) } else { cx.fn_pos(&item_span) };
        let end = end_pos(&pos, &item_span, &body.span);
        let mut l = Lower {
            cx,
            body,
            f: Func { id: id.clone(), symbol: clean_symbol(&id), exported: true, entry: false, recv: false, pos, end, params: vec![], results: vec![], locals: vec![], blocks: vec![] },
            cur: 0,
            var: vec![],
            cells: HashSet::new(),
            span: item_span,
            guards: HashMap::new(),
            block_writes: HashSet::new(),
            discr_of: HashMap::new(),
            const_idx: const_index_locals(body),
            fixed_elems: !slices_an_array(body),
            normal: HashSet::new(),
            drop_variants: HashMap::new(),
        };
        l.run();
        // a closure takes itself as its first parameter, as a method does: a call through
        // Fn::call that the caller made with a closure of a known type is told apart by it
        l.f.recv = is_closure_body(body);
        l.f
    }

    // --- plumbing -----------------------------------------------------------

    fn new_local(&mut self, name: &str, ty: Option<&Ty>) -> usize {
        let (t, c) = match ty {
            Some(t) => (type_id(t), class_of(t)),
            None => (String::new(), ""),
        };
        self.f.locals.push(Local { name: name.to_string(), ty: t, class: c });
        self.f.locals.len() - 1
    }

    fn pointer_local(&mut self, name: &str) -> usize {
        self.f.locals.push(Local { name: name.to_string(), ty: String::new(), class: "pointer" });
        self.f.locals.len() - 1
    }

    /// A construct that is not lowered: said in the IR, so that the core records it (a
    /// stream without it answers "nothing flows here" about code that was not read).
    fn unsupported(&mut self, reason: &str, pos: &Pos) {
        self.emit("unsupported", &[], &[], pos, json!({"reason": reason}));
    }

    /// The fields of the `alloc` of the environment of the closure `def`: its type and class, and `func`, the ID of the function of
    /// the closure (the type names only the place where the closure is written, and a macro that writes a closure many times at
    /// one place makes many functions there). A closure whose body is not in the stream (not read, or skipped) has no function to
    /// name, so `func` is left out and the reader tells it by the type.
    fn closure_alloc(&self, def: rustc_public::ty::ClosureDef, ty: &Ty, class: &str) -> Value {
        let mut m = json!({"type": type_id(ty), "class": class});
        if let Some(id) = closure_func(&self.cx.bodies, def) {
            m["func"] = json!(id);
        }
        m
    }

    fn emit(&mut self, op: &str, dsts: &[usize], args: &[usize], pos: &Pos, extra: Value) {
        let mut m = Map::new();
        m.insert("op".into(), json!(op));
        if !dsts.is_empty() {
            m.insert("dsts".into(), json!(dsts));
        }
        if !args.is_empty() {
            m.insert("args".into(), json!(args));
        }
        if !pos.is_none() {
            m.insert("pos".into(), pos.to_json());
        }
        if let Value::Object(e) = extra {
            for (k, v) in e {
                m.insert(k, v);
            }
        }
        self.f.blocks[self.cur].instrs.push(Value::Object(m));
    }

    fn here(&mut self) -> Pos {
        let s = self.span.clone();
        self.cx.pos(&s)
    }

    fn new_block(&mut self) -> usize {
        self.f.blocks.push(Block::default());
        self.f.blocks.len() - 1
    }

    fn jump(&mut self, to: usize) {
        let b = &mut self.f.blocks[self.cur];
        b.term = Some(json!({"kind": "jump"}));
        b.succs.push(json!({"to": to, "kind": "normal"}));
    }

    fn branch(&mut self, cond: usize, t: usize, f: usize, pos: &Pos) {
        let b = &mut self.f.blocks[self.cur];
        let mut term = json!({"kind": "branch", "cond": cond});
        if !pos.is_none() {
            term["cond_pos"] = pos.to_json();
        }
        b.term = Some(term);
        b.succs.push(json!({"to": t, "kind": "true"}));
        b.succs.push(json!({"to": f, "kind": "false"}));
    }

    /// The value of something the IR does not model (a discriminant, a length, a runtime check): a constant of no kind. It must not be an
    /// int 0: ir.PruneConstBranches reads a comparison of two constants as decided, and `discr == 0` of a placeholder would cut every arm
    /// of an enum but the first.
    fn unknown_value(&mut self, pos: &Pos) -> usize {
        let d = self.new_local("", None);
        self.emit("const", &[d], &[], pos, json!({"const": {"kind": "nil"}}));
        d
    }

    fn constant_int(&mut self, v: i64, pos: &Pos) -> usize {
        let d = self.new_local("", None);
        self.emit("const", &[d], &[], pos, json!({"const": {"kind": "int", "value": v.to_string()}}));
        d
    }

    // --- the body -------------------------------------------------------------

    fn run(&mut self) {
        let body = self.body;
        self.normal = crate::dropvariant::normal_blocks(body);
        self.drop_variants = crate::dropvariant::drop_variants(body, &self.normal);
        for _ in 0..body.blocks.len() {
            self.f.blocks.push(Block::default());
        }
        self.guards = bool_guards(body);
        // which locals live in cells: those whose address is taken
        for bb in &body.blocks {
            for st in &bb.statements {
                if let StatementKind::Assign(_, rv) = &st.kind {
                    let place = match rv {
                        Rvalue::Ref(_, _, p) | Rvalue::AddressOf(_, p) | Rvalue::Reborrow(_, _, p) => Some(p),
                        // default-ok: the rvalues that take no address do not put a local in a cell
                        _ => None,
                    };
                    if let Some(p) = place {
                        if !matches!(p.projection.first(), Some(ProjectionElem::Deref)) {
                            self.cells.insert(p.local);
                        }
                    }
                }
            }
        }
        // a local that is written through a field of a struct that it holds by value (`o.inner.a = x`) lives in a cell too: the IR has no
        // way to say "the field `a` of what the field `inner` of `o` holds" for a value (the load of `inner` is a copy, and the store
        // lands in the copy), but it has the address of a field of a cell
        for bb in &body.blocks {
            for st in &bb.statements {
                if let StatementKind::Assign(p, _) = &st.kind {
                    if writes_into_inner_aggregate(p, body.locals()[p.local].ty) {
                        self.cells.insert(p.local);
                    }
                }
            }
            if let TerminatorKind::Call { destination: p, .. } = &bb.terminator.kind {
                if writes_into_inner_aggregate(p, body.locals()[p.local].ty) {
                    self.cells.insert(p.local);
                }
            }
        }
        // the same for a chain of two or more fields of values that ends at a pointer (`s.repo.db.v`, `let b = s.repo.db`), in a read as
        // well as in a write: each load of a field of a value is a copy, and the copies the write and the read make are not the same
        self.cells.extend(field_chains_to_pointer(body));
        self.discr_of = discr_of_cells(body, &self.cells);
        let mut names: HashMap<usize, String> = HashMap::new();
        for d in &body.var_debug_info {
            if let VarDebugInfoContents::Place(p) = &d.value {
                if p.projection.is_empty() {
                    names.insert(p.local, d.name.clone());
                }
            }
        }
        for (i, d) in body.locals().iter().enumerate() {
            let name = names.get(&i).cloned().unwrap_or_default();
            let cell = self.cells.contains(&i);
            let l = if cell { self.pointer_local(&name) } else { self.new_local(&name, Some(&d.ty)) };
            self.var.push(l);
        }
        self.f.results = vec![type_id(&body.ret_local().ty)];
        // the prologue: parameters, and the cells
        self.cur = 0;
        // the parameters are where the function is: a source that is a parameter is
        // shown there
        let pos = self.here();
        let nargs = body.arg_locals().len();
        for i in 1..=nargs {
            let d = &body.locals()[i];
            let name = names.get(&i).cloned().unwrap_or_default();
            self.f.params.push(json!({"name": name, "type": type_id(&d.ty), "class": class_of(&d.ty), "display": type_id(&d.ty)}));
            if self.cells.contains(&i) {
                let v = self.new_local(&name, Some(&d.ty));
                self.emit("param", &[v], &[], &pos, json!({"index": i - 1}));
                self.emit("alloc", &[self.var[i]], &[], &pos, json!({"type": type_id(&d.ty), "class": class_of(&d.ty)}));
                self.emit("store", &[], &[self.var[i], v], &pos, json!({}));
            } else {
                self.emit("param", &[self.var[i]], &[], &pos, json!({"index": i - 1}));
            }
        }
        for i in 0..body.locals().len() {
            if self.cells.contains(&i) && !(1..=nargs).contains(&i) {
                let d = &body.locals()[i];
                self.emit("alloc", &[self.var[i]], &[], &pos, json!({"type": type_id(&d.ty), "class": class_of(&d.ty)}));
            }
        }
        for (i, bb) in body.blocks.iter().enumerate() {
            self.cur = i;
            self.block_writes.clear();
            for st in &bb.statements {
                self.span = st.source_info.span.clone();
                self.statement(&st.kind);
            }
            self.span = bb.terminator.source_info.span.clone();
            self.terminator(&bb.terminator.kind);
        }
    }

    fn statement(&mut self, k: &StatementKind) {
        match k {
            StatementKind::Assign(place, rv) => {
                let pos = self.here();
                let dst = if place.projection.is_empty() && !self.cells.contains(&place.local) { Some(self.var[place.local]) } else { None };
                // `a && b` is `if a { b } else { false }`: where `a` is false the result is `a` itself, which is how the data of `a` reaches it (the
                // else arm assigns a constant, and a branch is no flow of data). The same for `||` and `true`.
                if let (Rvalue::Use(Operand::Constant(c), _), Some(&(g, val))) = (rv, self.guards.get(&self.cur)) {
                    if const_bool(c) == Some(val) && !self.block_writes.contains(&g) {
                        let v = self.read_local(g, &pos);
                        let d = dst.unwrap_or_else(|| self.new_local("", None));
                        self.emit("copy", &[d], &[v], &pos, json!({}));
                        if dst.is_none() {
                            self.write_place(place, d, &pos);
                        }
                        self.block_writes.insert(place.local);
                        return;
                    }
                }
                self.block_writes.insert(place.local);
                let v = self.rvalue(rv, dst, &pos);
                if dst.is_none() || dst != Some(v) {
                    self.write_place(place, v, &pos);
                }
            }
            // ptr::copy_nonoverlapping (and what the standard library makes of
            // it, in slice copies): what src points to is stored where dst points
            StatementKind::Intrinsic(NonDivergingIntrinsic::CopyNonOverlapping(c)) => {
                let pos = self.here();
                let src = self.operand(&c.src, &pos);
                let dst = self.operand(&c.dst, &pos);
                let v = self.new_local("", None);
                self.emit("load", &[v], &[src], &pos, json!({}));
                self.emit("store", &[], &[dst, v], &pos, json!({}));
            }
            // the rest (storage markers, retags, assumptions, coverage, ...)
            // moves no data of the program
            _ => {}
        }
    }

    // --- places ---------------------------------------------------------------

    fn start(&self, p: &Place) -> Walk {
        let ty = self.body.locals()[p.local].ty;
        let cur = if self.cells.contains(&p.local) { Cur::Ptr(self.var[p.local]) } else { Cur::Val(self.var[p.local]) };
        Walk { cur, ty, variant: None, by_value: self.cells.contains(&p.local) }
    }

    fn field_name(&self, w: &Walk, i: usize) -> String {
        // a field of the environment of a closure is named for the closure: every closure has fields `0`, `1` of
        // its own, and a call that cannot tell which closure it runs (`Fn::call` on a type parameter: every
        // closure that fits) must not mix what one closure keeps in its field `0` with what another keeps in its
        // field `0`
        if let TyKind::RigidTy(RigidTy::Closure(def, _)) = w.ty.kind() {
            return closure_field(def, i);
        }
        // the same for what an `async` block or an `async fn` captures (its upvars: the fields of the coroutine that
        // are not a state the coroutine saves across an `.await`). Named for the body of the coroutine
        // (a path with `{closure#N}`, as a closure's name is), so that a function that is captured by two blocks is
        // not mixed with another one's `0`
        // A local that the coroutine saves across an `.await` is a field of a state of it (a variant: `Downcast`), and is named
        // for the state too: the body moves its parameters there, and calls them from there
        if let TyKind::RigidTy(RigidTy::Coroutine(def, _)) = w.ty.kind() {
            return match w.variant {
                None => coroutine_field(def, i),
                Some(vi) => format!("{}.s{}.{}", def.name(), format!("{:?}", vi).chars().filter(|c| c.is_ascii_digit()).collect::<String>(), i),
            };
        }
        if let TyKind::RigidTy(RigidTy::Adt(def, _)) = w.ty.kind() {
            let found = match w.variant {
                Some(vi) => def.variant(vi),
                None => def.variants_iter().next(),
            };
            if let Some(v) = found {
                // the fields of a union share their memory: what is written to one is read from another, so they are one slot
                // (the unions of the standard library read one field only, and keep their names)
                if matches!(def.kind(), AdtKind::Union) && !is_std_name(&def.name()) {
                    return "union".to_string();
                }
                let fields = v.fields();
                let fname = fields.get(i).map(|f| f.name.clone()).unwrap_or_else(|| i.to_string());
                if matches!(def.kind(), AdtKind::Enum) {
                    return format!("{}.{}", v.name(), fname);
                }
                return fname;
            }
        }
        i.to_string()
    }

    fn pointee_value(&mut self, w: &Walk, pos: &Pos) -> usize {
        match w.cur {
            Cur::Ptr(c) => {
                let d = self.new_local("", Some(&w.ty));
                self.emit("load", &[d], &[c], pos, json!({}));
                d
            }
            Cur::Val(v) => v,
        }
    }

    /// Takes one step into the place. `last` is the last step of a read: a
    /// field read through an address is then one access.
    fn step(&mut self, w: &mut Walk, e: &ProjectionElem, last: bool, pos: &Pos) {
        match e {
            ProjectionElem::Deref => {
                let ptr = self.pointee_value(w, pos);
                w.ty = match w.ty.kind() {
                    TyKind::RigidTy(RigidTy::Ref(_, t, _)) | TyKind::RigidTy(RigidTy::RawPtr(t, _)) => t,
                    TyKind::RigidTy(RigidTy::Adt(_, args)) => match args.0.first() {
                        Some(GenericArgKind::Type(t)) => *t,
                        // default-ok: not a syntax kind: the type of the place after a dereference: a type that is not listed stays as it is
                        _ => w.ty,
                    },
                    // default-ok: not a syntax kind: the type of the place after a dereference: a type that is not listed stays as it is
                    _ => w.ty,
                };
                w.cur = Cur::Ptr(ptr);
                w.variant = None;
                w.by_value = false;
            }
            ProjectionElem::Field(_, fty) if is_smart_pointer(&w.ty) => {
                // The inside of a Box, a Unique, a NonNull: they are the
                // pointer itself, as far as the data is concerned.
                if let Cur::Ptr(_) = w.cur {
                    let v = self.pointee_value(w, pos);
                    w.cur = Cur::Val(v);
                }
                w.ty = *fty;
                w.variant = None;
            }
            ProjectionElem::Field(i, fty) => {
                // the fields of a union are one slot, but the fields of a struct inside a union field are still apart
                // (`u.a.x` written, `u.b.y` read): what is written to one of them is not followed to another, so it is said
                if !last {
                    if let (TyKind::RigidTy(RigidTy::Adt(def, _)), TyKind::RigidTy(RigidTy::Adt(..) | RigidTy::Tuple(_))) = (w.ty.kind(), fty.kind()) {
                        if matches!(def.kind(), AdtKind::Union) && !is_std_name(&def.name()) {
                            self.unsupported("a field of a struct inside a union field: the union is one slot, but the fields below it are apart, and what is written to one is not followed to another", pos);
                        }
                    }
                }
                let name = self.field_name(w, *i);
                match w.cur {
                    Cur::Ptr(p) if !last => {
                        let d = self.pointer_local("");
                        self.emit("addr_of", &[d], &[p], pos, json!({"path": [{"kind": "field", "field": name}]}));
                        w.cur = Cur::Ptr(d);
                        // the slot of a field: an array in it is held by value
                        w.by_value = true;
                    }
                    Cur::Ptr(p) => {
                        let d = self.new_local("", Some(fty));
                        self.emit("field_load", &[d], &[p], pos, json!({"field": name, "folded": true, "addr_pos": pos.to_json()}));
                        w.cur = Cur::Val(d);
                    }
                    Cur::Val(v) => {
                        let d = self.new_local("", Some(fty));
                        self.emit("field_load", &[d], &[v], pos, json!({"field": name}));
                        w.cur = Cur::Val(d);
                    }
                }
                w.ty = *fty;
                w.variant = None;
            }
            ProjectionElem::Index(l) => {
                let elem = self.elem_no(&w.ty, self.const_idx.get(l).copied());
                let idx = self.read_local(*l, pos);
                self.index_step(w, idx, elem, last, pos);
            }
            ProjectionElem::ConstantIndex { offset, from_end, .. } => {
                let elem = self.elem_no(&w.ty, constant_index_k(&w.ty, *offset, *from_end));
                let idx = self.constant_int(*offset as i64, pos);
                self.index_step(w, idx, elem, last, pos);
            }
            ProjectionElem::Subslice { .. } => {}
            ProjectionElem::Downcast(v) => {
                w.variant = Some(*v);
            }
            ProjectionElem::OpaqueCast(t) => {
                w.ty = *t;
            }
        }
    }

    /// `Instr.Index` of an access to the element `k` (see `elem_number`), 0 where the body does not tell the elements apart.
    fn elem_no(&self, container: &Ty, k: Option<u64>) -> usize {
        if self.fixed_elems {
            elem_number(container, k)
        } else {
            0
        }
    }

    /// An array that the place holds by value: the walk goes on from the pointer to its elements.
    fn into_array(&mut self, w: &mut Walk, pos: &Pos) {
        if let (Cur::Ptr(p), TyKind::RigidTy(RigidTy::Array(..)), true) = (&w.cur, w.ty.kind(), w.by_value) {
            let d = self.pointer_local("");
            self.emit("addr_of", &[d], &[*p], pos, json!({"path": [{"kind": "deref"}]}));
            w.cur = Cur::Ptr(d);
            w.by_value = false;
        }
    }

    fn index_step(&mut self, w: &mut Walk, idx: usize, elem_no: usize, last: bool, pos: &Pos) {
        self.into_array(w, pos);
        let elem = match w.ty.kind() {
            TyKind::RigidTy(RigidTy::Array(t, _)) | TyKind::RigidTy(RigidTy::Slice(t)) => t,
            // default-ok: not a syntax kind: the type of an element: a type that is not listed stays as it is
            _ => w.ty,
        };
        match w.cur {
            Cur::Ptr(p) if !last => {
                let d = self.pointer_local("");
                // the address of the element k+1: its own cell ("[k]"), unless the element is a pointer or a container, which are any
                // element as in Go (goir.addrElem)
                let one = elem_no > 0 && !matches!(class_of(&elem), "pointer" | "container");
                let step = if one { json!({"kind": "index", "field": elem_no.to_string()}) } else { json!({"kind": "index"}) };
                self.emit("addr_of", &[d], &[p], pos, json!({"path": [step]}));
                w.cur = Cur::Ptr(d);
                // the slot of an element: an array in it is held by value
                w.by_value = true;
            }
            Cur::Ptr(p) => {
                let d = self.new_local("", Some(&elem));
                self.emit("index_load", &[d], &[p, idx], pos, with_index(json!({"folded": true, "addr_pos": pos.to_json()}), elem_no));
                w.cur = Cur::Val(d);
            }
            Cur::Val(v) => {
                let d = self.new_local("", Some(&elem));
                self.emit("index_load", &[d], &[v, idx], pos, with_index(json!({}), elem_no));
                w.cur = Cur::Val(d);
            }
        }
        w.ty = elem;
        w.variant = None;
    }

    fn read_local(&mut self, l: usize, pos: &Pos) -> usize {
        if self.cells.contains(&l) {
            let ty = self.body.locals()[l].ty;
            let d = self.new_local("", Some(&ty));
            self.emit("load", &[d], &[self.var[l]], pos, json!({}));
            d
        } else {
            self.var[l]
        }
    }

    fn read_place(&mut self, p: &Place, pos: &Pos) -> usize {
        let mut w = self.start(p);
        let n = p.projection.len();
        for (i, e) in p.projection.iter().enumerate() {
            let last = i + 1 == n && !matches!(e, ProjectionElem::Deref);
            self.step(&mut w, e, last, pos);
        }
        self.pointee_value(&w, pos)
    }

    /// A pointer to the place.
    fn ref_place(&mut self, p: &Place, pos: &Pos) -> usize {
        let mut w = self.start(p);
        for e in &p.projection {
            self.step(&mut w, e, false, pos);
        }
        match w.cur {
            Cur::Ptr(c) => c,
            Cur::Val(v) => v,
        }
    }

    fn write_place(&mut self, p: &Place, value: usize, pos: &Pos) {
        let n = p.projection.len();
        if n == 0 {
            if self.cells.contains(&p.local) {
                self.emit("store", &[], &[self.var[p.local], value], pos, json!({}));
            } else {
                self.emit("copy", &[self.var[p.local]], &[value], pos, json!({}));
            }
            return;
        }
        let mut w = self.start(p);
        for e in &p.projection[..n - 1] {
            self.step(&mut w, e, false, pos);
        }
        match &p.projection[n - 1] {
            ProjectionElem::Deref => {
                let ptr = self.pointee_value(&w, pos);
                self.emit("store", &[], &[ptr, value], pos, json!({}));
            }
            ProjectionElem::Field(i, _) => {
                let name = self.field_name(&w, *i);
                let (base, folded) = match w.cur {
                    Cur::Ptr(c) => (c, true),
                    Cur::Val(v) => (v, false),
                };
                let mut extra = json!({"field": name});
                if folded {
                    extra["folded"] = json!(true);
                    extra["addr_pos"] = pos.to_json();
                }
                self.emit("field_store", &[], &[base, value], pos, extra);
            }
            ProjectionElem::Index(l) => {
                let elem = self.elem_no(&w.ty, self.const_idx.get(l).copied());
                let idx = self.read_local(*l, pos);
                self.into_array(&mut w, pos);
                self.index_store(&w, idx, elem, value, pos);
            }
            ProjectionElem::ConstantIndex { offset, from_end, .. } => {
                let elem = self.elem_no(&w.ty, constant_index_k(&w.ty, *offset, *from_end));
                let idx = self.constant_int(*offset as i64, pos);
                self.into_array(&mut w, pos);
                self.index_store(&w, idx, elem, value, pos);
            }
            other => {
                // a write through a projection that is not lowered (a cast of the type of the place)
                let _ = value;
                self.unsupported(&format!("a write through the projection {:?}", other), pos);
            }
        }
    }

    fn index_store(&mut self, w: &Walk, idx: usize, elem_no: usize, value: usize, pos: &Pos) {
        let (base, folded) = match w.cur {
            Cur::Ptr(c) => (c, true),
            Cur::Val(v) => (v, false),
        };
        let mut extra = with_index(json!({}), elem_no);
        if folded {
            extra["folded"] = json!(true);
            extra["addr_pos"] = pos.to_json();
        }
        self.emit("index_store", &[], &[base, idx, value], pos, extra);
    }

    // --- operands and values ------------------------------------------------

    fn operand(&mut self, o: &Operand, pos: &Pos) -> usize {
        match o {
            Operand::Copy(p) | Operand::Move(p) => self.read_place(p, pos),
            Operand::Constant(c) => self.constant(&c.const_, pos),
            Operand::RuntimeChecks(_) => self.unknown_value(pos),
        }
    }

    fn constant(&mut self, c: &MirConst, pos: &Pos) -> usize {
        let ty = c.ty();
        let d = self.new_local("", Some(&ty));
        // a function used as a value
        if let TyKind::RigidTy(RigidTy::FnDef(def, args)) = ty.kind() {
            let name = resolve(def, &args).map(|i| definition_name(&i).unwrap_or_else(|| i.name())).unwrap_or_else(|| crate::names::def_name(&def));
            self.emit("make_closure", &[d], &[], pos, json!({"func": name}));
            return d;
        }
        // a closure that captures nothing: a value of its own type, with no fields
        if let TyKind::RigidTy(RigidTy::Closure(def, _)) = ty.kind() {
            let extra = self.closure_alloc(def, &ty, class_of(&ty));
            self.emit("alloc", &[d], &[], pos, extra);
            return d;
        }
        // a reference to a static: the address of the one variable every
        // function that names it sees (an alert table that a handler fills and a
        // timer reads)
        if let ConstantKind::Allocated(alloc) = c.kind() {
            if let Some(name) = static_of(&ty, alloc) {
                self.emit("addr_of", &[d], &[], pos, json!({"global": name}));
                return d;
            }
        }
        if let ConstantKind::Unevaluated(u) = c.kind() {
            if let Some(n) = u.promoted {
                let fns = self.cx.promoted.get(&(u.def.name(), n)).cloned().unwrap_or_default();
                for name in fns {
                    let t = self.new_local("", None);
                    self.emit("make_closure", &[t], &[], pos, json!({"func": name}));
                }
            }
        }
        let k = match c.kind() {
            ConstantKind::Allocated(alloc) => const_of(&ty, alloc),
            // the pattern of a `match` on a string or an integer (`"alpha" =>`) is a constant of the type system (a value that
            // rustc has already evaluated), not an allocation of the body: the same bytes, read the same way
            ConstantKind::Ty(tc) => match tc.kind() {
                TyConstKind::Value(t, alloc) => const_of(t, alloc),
                // default-ok: a parameter, a bound or an unevaluated constant of the type system has no value here
                _ => json!({"kind": "nil"}),
            },
            _ => json!({"kind": "nil"}),
        };
        self.emit("const", &[d], &[], pos, json!({"const": k}));
        d
    }

    fn rvalue(&mut self, rv: &Rvalue, dst: Option<usize>, pos: &Pos) -> usize {
        let ty = rv.ty(self.body.locals()).ok();
        if ty.is_none() {
            // lowered without a type: a condition on the type of this value (`when_arg_type`) does not hold of it, and a
            // sink that asks for the type is missed. Said at the place (what input does this: not known; no fixture)
            self.unsupported("the type of this value is not known: a condition on its type does not apply to it", pos);
        }
        let out = |me: &mut Self| match dst {
            Some(d) => d,
            None => me.new_local("", ty.as_ref()),
        };
        match rv {
            Rvalue::Use(o, _) => {
                let v = self.operand(o, pos);
                match dst {
                    Some(d) if d != v => {
                        self.emit("copy", &[d], &[v], pos, json!({}));
                        d
                    }
                    // default-ok: not a syntax kind: the destination is the local that holds the value, or none
                    _ => v,
                }
            }
            Rvalue::CopyForDeref(p) => {
                let v = self.read_place(p, pos);
                match dst {
                    Some(d) if d != v => {
                        self.emit("copy", &[d], &[v], pos, json!({}));
                        d
                    }
                    // default-ok: not a syntax kind: the destination is the local that holds the value, or none
                    _ => v,
                }
            }
            Rvalue::Ref(_, _, p) | Rvalue::AddressOf(_, p) | Rvalue::Reborrow(_, _, p) => {
                let v = self.ref_place(p, pos);
                match dst {
                    Some(d) if d != v => {
                        self.emit("copy", &[d], &[v], pos, json!({}));
                        d
                    }
                    // default-ok: not a syntax kind: the destination is the local that holds the value, or none
                    _ => v,
                }
            }
            Rvalue::BinaryOp(op, a, b) | Rvalue::CheckedBinaryOp(op, a, b) => {
                let x = self.operand(a, pos);
                let y = self.operand(b, pos);
                let d = out(self);
                self.emit("binop", &[d], &[x, y], pos, json!({"operator": bin_op(op)}));
                d
            }
            Rvalue::UnaryOp(op, a) => {
                let x = self.operand(a, pos);
                let d = out(self);
                let o = match op {
                    UnOp::Not => "!",
                    UnOp::Neg => "-",
                    UnOp::PtrMetadata => "len",
                };
                self.emit("unop", &[d], &[x], pos, json!({"operator": o}));
                d
            }
            Rvalue::Cast(kind, a, t) => {
                let x = self.operand(a, pos);
                // `&P` made `&dyn Debug` (`dbg!` does it before it formats): see `fmt_impls_of`
                if matches!(kind, CastKind::PointerCoercion(PointerCoercion::Unsize)) {
                    if let Ok(from) = a.ty(self.body.locals()) {
                        for tr in ["Debug", "Display"] {
                            if is_ref_to_dyn(t, tr) {
                                if let Some(f) = self.fmt_impl_of_type(tr, &from) {
                                    let span = self.span.clone();
                                    let body = self.body.span.clone();
                                    let mut at = self.cx.callsite_pos(pos, &span, &body);
                                    // the `fmt` of a field that `#[derive(Debug)]` calls is the derive's call, not the field's: the derive is where the project says it
                                    if let Some(d) = (self.cx.derive_site)(&span) {
                                        let p = self.cx.pos(&d);
                                        if !p.is_none() && !std::path::Path::new(&p.file).is_absolute() {
                                            at = p;
                                        }
                                    }
                                    self.fmt_impl_call(&f, &format!("std::fmt::{}::fmt", tr), x, ref_depth(&from).saturating_sub(1), &at);
                                }
                            }
                        }
                    }
                }
                let d = out(self);
                // `&[T; N]` made `&[T]`: the pointer to the array, which a pointer to the slot that holds the array by value is, becomes the pointer
                // to its elements (as `into_array` goes on from a pointer to it), which the reads of the slice go through. A `convert` would lose
                // the cell
                let unsize = matches!(kind, CastKind::PointerCoercion(PointerCoercion::Unsize));
                let from_array = a.ty(self.body.locals()).ok().map_or(false, |f| match f.kind() {
                    TyKind::RigidTy(RigidTy::Ref(_, p, _)) | TyKind::RigidTy(RigidTy::RawPtr(p, _)) => matches!(p.kind(), TyKind::RigidTy(RigidTy::Array(..))),
                    // default-ok: not a syntax kind: the type that is cast: only a pointer to an array is the case here
                    _ => false,
                });
                if unsize && from_array && self.f.locals[x].class == "pointer" {
                    self.emit("addr_of", &[d], &[x], pos, json!({"path": [{"kind": "deref"}]}));
                } else {
                    self.emit("convert", &[d], &[x], pos, json!({"operator": "convert", "type": type_id(t)}));
                }
                d
            }
            Rvalue::Aggregate(kind, ops) => {
                let vals: Vec<usize> = ops.iter().map(|o| self.operand(o, pos)).collect();
                let d = out(self);
                let cls = ty.as_ref().map(class_of).unwrap_or("struct");
                let extra = match (kind, ty.as_ref()) {
                    (AggregateKind::Closure(def, _), Some(t)) => self.closure_alloc(*def, t, cls),
                    // default-ok: not a syntax kind: only a closure says the function of its environment: the other kinds are an alloc of a type
                    _ => json!({"type": ty.as_ref().map(type_id).unwrap_or_default(), "class": cls}),
                };
                self.emit("alloc", &[d], &[], pos, extra);
                for (i, v) in vals.iter().enumerate() {
                    let name = match kind {
                        AggregateKind::Adt(_, vi, _, _, active) => match ty.as_ref() {
                            // a union holds one of its fields: the one that is written, not the operand's place
                            Some(t) => {
                                let w = Walk { cur: Cur::Val(d), ty: *t, variant: Some(*vi), by_value: false };
                                self.field_name(&w, active.unwrap_or(i))
                            }
                            None => i.to_string(),
                        },
                        AggregateKind::Closure(def, _) => closure_field(*def, i),
                        AggregateKind::Coroutine(def, _) => coroutine_field(*def, i),
                        // default-ok: not a syntax kind: the name of a field of an aggregate: the other kinds number them
                        _ => i.to_string(),
                    };
                    if matches!(kind, AggregateKind::Array(_)) {
                        let idx = self.constant_int(i as i64, pos);
                        // the element i of a literal has a cell of its own (a literal of many elements is one cell)
                        let elem = match ty.as_ref() {
                            Some(t) => self.elem_no(t, Some(i as u64)),
                            None => 0,
                        };
                        self.emit("index_store", &[], &[d, idx, *v], pos, with_index(json!({}), elem));
                    } else {
                        self.emit("field_store", &[], &[d, *v], pos, json!({"field": name}));
                    }
                }
                // The poll of a coroutine is not followed through a future that is a type parameter (`block_on<F: Future>`): the call has no body
                // to name, the models move the taint with the path it has (the upvars of the coroutine) and the body reads the `Poll` it returns.
                // The candidates of the poll would be the bodies of every coroutine of the crate, and `valuecalls` narrows only a call through
                // `Fn::call` to the function value that reaches it: the sources inside the other coroutines would be mixed into every poll (the
                // decoys of the cell F/rust/async-await of the zoo). So the values that go through an `.await` or a `block_on` are left to the
                // eager run below: the `Poll` of a future that is not known is read from the `Ready.0` that the eager run put there, not from
                // a call to the poll.
                //
                // An `async fn` makes a coroutine that holds its arguments, and its
                // body runs when something polls it: a framework's executor, which
                // is not in the code that is read. The body is run here, as if the
                // coroutine were polled at once: whatever the executor does with it,
                // the body does with the arguments it was given.
                if let AggregateKind::Coroutine(def, _) = kind {
                    let body = def.name();
                    if self.cx.bodies.contains(&body) {
                        // the body takes the coroutine as `Pin<&mut Self>`: a box with the
                        // pointer in its field, as the body reads it
                        // (`&mut coroutine` is the cell the coroutine is in)
                        let cell = self.new_local("", None);
                        self.f.locals[cell].class = "pointer";
                        self.emit("alloc", &[cell], &[], pos, json!({"type": ty.as_ref().map(type_id).unwrap_or_default(), "class": "pointer"}));
                        self.emit("store", &[], &[cell, d], pos, json!({}));
                        let pin = self.new_local("", None);
                        self.emit("alloc", &[pin], &[], pos, json!({"type": "std::pin::Pin", "class": "struct"}));
                        self.emit("field_store", &[], &[pin, cell], pos, json!({"field": "pointer"}));
                        let resume = self.constant_int(0, pos);
                        let r = self.new_local("", None);
                        self.emit("call", &[r], &[pin, resume], pos, json!({"callee": {"kind": "static", "func": body, "symbol": clean_symbol(&body)}}));
                        // What the body returns is the `Poll::Ready` of its output. A poll that is only a model
                        // (`Future::poll` of a future that is a parameter of the function that polls it) moves what
                        // the future holds, and the `Poll` it gives back is read at `Ready.0`: the output is put
                        // there, in the future itself, so that a function that is given the future and polls it
                        // finds what the body made of what it captured (a summary reads `Ready.0` of its parameter).
                        let out = self.new_local("", None);
                        self.emit("field_load", &[out], &[r], pos, json!({"field": "Ready.0"}));
                        self.emit("field_store", &[], &[d, out], pos, json!({"field": "Ready.0"}));
                    } else {
                        // the body is not in the stream (not read, or skipped): what the future does with what it holds is not followed
                        self.unsupported("the body of a coroutine (an async block or fn, a gen block) is not read: what it does with what it captured is not followed", pos);
                    }
                }
                d
            }
            Rvalue::Repeat(o, _) => {
                let v = self.operand(o, pos);
                let d = out(self);
                self.emit("alloc", &[d], &[], pos, json!({"type": ty.as_ref().map(type_id).unwrap_or_default(), "class": "container"}));
                let idx = self.constant_int(0, pos);
                self.emit("index_store", &[], &[d, idx, v], pos, json!({}));
                d
            }
            // a thread local is a variable of its own, as a static is
            Rvalue::ThreadLocalRef(item) => {
                let d = out(self);
                self.emit("addr_of", &[d], &[], pos, json!({"global": item.name()}));
                d
            }
            // lengths, discriminants, sizes: values that carry no data of the program
            Rvalue::Discriminant(_) | Rvalue::Len(_) => {
                let d = out(self);
                self.emit("const", &[d], &[], pos, json!({"const": {"kind": "nil"}}));
                d
            }
            // what is not known here is said, not taken for a value without data
            other => {
                let d = out(self);
                let name = format!("{:?}", other);
                let name = name.split(|c: char| c == '(' || c == ' ' || c == '{').next().unwrap_or("").to_string();
                self.unsupported(&format!("rvalue {}", name), pos);
                self.emit("const", &[d], &[], pos, json!({"const": {"kind": "nil"}}));
                d
            }
        }
    }

    // --- terminators --------------------------------------------------------

    /// The payload fields that an edge of a `match` on a local enum that has a cell (a `ref mut` or a `&mut` of it is taken) cannot hold: those
    /// of the variants that the edge does not select (the places `(_1 as V).i`), for each tested value in order and for `otherwise`. The
    /// analysis does not follow the discriminant, so without them the edge of another variant keeps what the payload of the variant held
    /// before the arm that writes over it, and the read after the `match` sees it. `None` when the switch is not on such an enum, or a
    /// tested value is not the discriminant of one variant (the value cannot be told, so nothing is said).
    fn variant_kills(&self, discr: &Operand, branches: &[(u128, usize)]) -> Option<(Vec<Vec<Place>>, Vec<Place>)> {
        let (Operand::Copy(p) | Operand::Move(p)) = discr else { return None };
        if !p.projection.is_empty() {
            return None;
        }
        let e = *self.discr_of.get(&p.local)?;
        let ty = self.body.locals()[e].ty;
        let TyKind::RigidTy(RigidTy::Adt(def, _)) = ty.kind() else { return None };
        let variants = def.variants();
        let values: Vec<u128> = variants.iter().map(|v| def.discriminant_for_variant(v.idx()).val).collect();
        let mut taken: Vec<Vec<usize>> = vec![];
        for (v, _) in branches {
            let m: Vec<usize> = (0..variants.len()).filter(|i| values[*i] == *v).collect();
            if m.is_empty() {
                return None;
            }
            taken.push(m);
        }
        let others: Vec<usize> = (0..variants.len()).filter(|i| !taken.iter().any(|t| t.contains(i))).collect();
        let kill = |selected: &[usize]| -> Vec<Place> {
            let mut out = vec![];
            for (i, v) in variants.iter().enumerate() {
                if selected.contains(&i) {
                    continue;
                }
                for j in 0..v.fields().len() {
                    out.push(Place { local: e, projection: vec![ProjectionElem::Downcast(v.idx()), ProjectionElem::Field(j, ty)] });
                }
            }
            out
        };
        Some((taken.iter().map(|t| kill(t)).collect(), kill(&others)))
    }

    /// The block an edge goes to: when it has fields to kill (`variant_kills`), a block of its own that writes a constant over each of them and
    /// goes on to `to`; `to` itself otherwise. The current block is left as it was.
    fn kill_edge(&mut self, kills: &[Place], to: usize, pos: &Pos) -> usize {
        if kills.is_empty() {
            return to;
        }
        let save = self.cur;
        let kb = self.new_block();
        self.cur = kb;
        for p in kills {
            let v = self.constant_int(0, pos);
            self.write_place(p, v, pos);
        }
        self.jump(to);
        self.cur = save;
        kb
    }

    fn terminator(&mut self, k: &TerminatorKind) {
        let pos = self.here();
        match k {
            TerminatorKind::Goto { target } => self.jump(*target),
            TerminatorKind::SwitchInt { discr, targets } => {
                let d = self.operand(discr, &pos);
                let branches: Vec<(u128, usize)> = targets.branches().collect();
                let kills = self.variant_kills(discr, &branches);
                for (i, (v, t)) in branches.into_iter().enumerate() {
                    let c = self.constant_int(v as i64, &pos);
                    let eq = self.new_local("", None);
                    self.f.locals[eq].ty = "bool".into();
                    self.f.locals[eq].class = "bool";
                    self.emit("binop", &[eq], &[d, c], &pos, json!({"operator": "=="}));
                    let next = self.new_block();
                    let t = match &kills {
                        Some((per_branch, _)) => self.kill_edge(&per_branch[i], t, &pos),
                        None => t,
                    };
                    self.branch(eq, t, next, &pos);
                    self.cur = next;
                }
                let other = match &kills {
                    Some((_, others)) => self.kill_edge(others, targets.otherwise(), &pos),
                    None => targets.otherwise(),
                };
                self.jump(other);
            }
            TerminatorKind::Return => {
                let r = self.read_local(0, &pos);
                let b = &mut self.f.blocks[self.cur];
                b.term = Some(json!({"kind": "return", "values": [r]}));
            }
            // the end of the life of a value: the call of its `Drop::drop`, which is code of
            // the program (it runs here, on the normal path, as much as in an unwind)
            TerminatorKind::Drop { place, target, .. } => {
                self.drop_call(place, &pos);
                self.jump(*target)
            }
            TerminatorKind::Assert { target, .. } => self.jump(*target),
            TerminatorKind::Call { func, args, destination, target, .. } => {
                let pos = self.method_call_pos(func, pos);
                self.call(func, args, destination, *target, &pos);
            }
            TerminatorKind::InlineAsm { operands, destination, .. } => {
                // what the assembly writes may come from anything it reads: a
                // call of a function without a body, whose result goes to every
                // output (what a model or the conservative default says of it)
                let mut ins = Vec::new();
                // the operands that are pointers: the assembly may write through them (`mov [{p}], {v}`). A `*const` is taken too: the
                // assembly does not obey the type (a `*const` made from a `*mut` is the usual way to hand a buffer over), so a raw pointer
                // is not told apart by its mutability, and a `&T` is left out because a shared reference is not written through
                let mut ptrs = Vec::new();
                for o in operands {
                    if let Some(v) = &o.in_value {
                        let l = self.operand(v, &pos);
                        ins.push(l);
                        if let Ok(t) = v.ty(self.body.locals()) {
                            if matches!(t.kind(), TyKind::RigidTy(RigidTy::Ref(_, _, Mutability::Mut)) | TyKind::RigidTy(RigidTy::RawPtr(_, _))) {
                                ptrs.push(l);
                            }
                        }
                    }
                }
                let d = self.new_local("", None);
                // the assembly is not read: it may write memory that the operands point to, read memory that no operand names, and
                // write one output from another only in the way the model says (every input to every output)
                self.unsupported("inline assembly: what it reads and writes is taken from its operands only", &pos);
                self.emit("call", &[d], &ins, &pos, json!({"callee": {"kind": "static", "func": "std::arch::asm", "symbol": "std::arch::asm"}}));
                for o in operands {
                    if let Some(p) = &o.out_place {
                        self.write_place(p, d, &pos);
                    }
                }
                // what the assembly computes from every input is stored where each pointer input points
                for l in ptrs {
                    self.emit("store", &[], &[l, d], &pos, json!({}));
                }
                match destination {
                    Some(t) => self.jump(*t),
                    None => self.f.blocks[self.cur].term = Some(json!({"kind": "unreachable"})),
                }
            }
            other => {
                // resume, abort and unreachable end the flow; a terminator that rustc_public adds
                // later must not end it without a word
                if !matches!(other, TerminatorKind::Resume | TerminatorKind::Abort | TerminatorKind::Unreachable) {
                    self.unsupported("a terminator that is not lowered", &pos);
                }
                self.f.blocks[self.cur].term = Some(json!({"kind": "unreachable"}));
            }
        }
    }

    /// The place of a call of a method that is written over several lines (`(D { id: 12 })\n    .get(true)`): the line of the method's name, as
    /// the place of a call of a function is the line of its name. The span of the call starts at the receiver; `pos` is kept when the name is on the
    /// first line, or is not found in the text.
    fn method_call_pos(&mut self, func: &Operand, pos: Pos) -> Pos {
        let Some(TyKind::RigidTy(RigidTy::FnDef(def, _))) = func.ty(self.body.locals()).ok().map(|t| t.kind()) else { return pos };
        let name = def.name();
        let name = name.rsplit("::").next().unwrap_or("");
        let span = self.span.clone();
        match self.cx.method_name_pos(&span, name) {
            Some(q) if q.line > pos.line => q,
            // default-ok: not a syntax kind: no method name found in the text, the place of the call stays
            _ => pos,
        }
    }

    fn call(&mut self, func: &Operand, args: &[Operand], dest: &Place, target: Option<usize>, pos: &Pos) {
        let span = self.span.clone();
        let mut vals: Vec<usize> = args.iter().map(|a| self.operand(a, pos)).collect();
        // the types of the arguments of a call through a function value: the closures are matched by them
        let mut fn_keys: Option<Vec<String>> = None;
        let fty = func.ty(self.body.locals()).ok();
        let ret_ty = dest.ty(self.body.locals()).ok();
        let mut callee = json!({"kind": "value"});
        // the `fmt` of the type that a formatting macro hands to std (`Argument::new_display::<T>(&x)`): see `fmt_impls_of`
        let mut fmt_impls: Vec<(usize, String, String, usize)> = Vec::new();
        match fty.as_ref().map(|t| t.kind()) {
            Some(TyKind::RigidTy(RigidTy::FnDef(def, gargs))) => {
                let def_name = clean_symbol(&crate::names::def_name(&def));
                let resolved = resolve(def, &gargs);
                if let Some(i) = resolved.as_ref() {
                    fmt_impls = self.fmt_impls_of(&def_name, i, &gargs);
                }
                let virtual_call = resolved.as_ref().map(|i| matches!(i.kind, InstanceKind::Virtual { .. })).unwrap_or(false);
                let inst = resolved.as_ref().map(|i| i.name());
                // the function that holds the code, named as the definition names it (in every crate)
                let defined = resolved.as_ref().and_then(definition_name);
                let is_trait = inst.as_ref().map(|n| n.starts_with('<')).unwrap_or(false) && !def_name.starts_with('<');
                // a closure called through Fn::call: its arguments come in a tuple
                if matches!(def_name.as_str(), "std::ops::Fn::call" | "std::ops::FnMut::call_mut" | "std::ops::FnOnce::call_once") && args.len() == 2 {
                    if let Ok(tt) = args[1].ty(self.body.locals()) {
                        if let TyKind::RigidTy(RigidTy::Tuple(tys)) = tt.kind() {
                            let tup = vals[1];
                            fn_keys = Some(tys.iter().map(closure_key).collect());
                            let mut spread = vec![vals[0]];
                            for (i, t) in tys.iter().enumerate() {
                                let d = self.new_local("", Some(t));
                                self.emit("field_load", &[d], &[tup], pos, json!({"field": i.to_string()}));
                                spread.push(d);
                            }
                            vals = spread;
                        }
                    }
                }
                let raw_def = crate::names::def_name(&def);
                // the name of an instance has the type arguments in it (`<W<u8> as Tr>::m`); the function that
                // the crate writes out has not (`<W<T> as Tr>::m`)
                let inst = match (&defined, inst) {
                    (Some(d), Some(_)) => Some(d.clone()),
                    (_, i) => i,
                };
                match inst {
                    // a call through a trait object: whichever impl the object has
                    // default-ok: a guarded arm of the call through a trait object: the arms below take the other cases and say what the callee is
                    _ if virtual_call && fn_keys.is_some() => {
                        // `f: &dyn Fn(String)`: the callee is a closure (its body is not an impl of the trait)
                        let cands = self.closure_candidates(&fn_keys.clone().unwrap_or_default());
                        callee = json!({"kind": "dynamic", "symbol": def_name, "candidates": cands});
                    }
                    // default-ok: a guarded arm of the call through a trait object: the arms below take the other cases and say what the callee is
                    _ if virtual_call => {
                        let cands = self.candidates(&def_name);
                        // by_trait: the merge adds the impls of the other crates of the workspace (and removes the mark). by_trait_def: where the
                        // trait is defined (the crate and the path), which the merge compares with the trait of each impl, and removes too
                        callee = json!({"kind": "dynamic", "symbol": def_name, "candidates": cands, "by_trait": true});
                        if let Some(t) = (self.cx.callee_trait)(def) {
                            callee["by_trait_def"] = json!(t);
                        }
                    }
                    // the body is the one of the definition the call resolves to. The trait's method of the same
                    // name is not it: an impl that overrides a default body is not the default
                    Some(name) if self.cx.bodies.contains(&name) || (defined.is_none() && self.cx.bodies.contains(&raw_def)) => {
                        let func = if self.cx.bodies.contains(&name) { name.clone() } else { raw_def.clone() };
                        let sym = if is_trait { def_name.clone() } else { clean_symbol(&func) };
                        callee = json!({"kind": "static", "func": func, "symbol": sym});
                    }
                    Some(name) => {
                        // a function that has no body here: the core finds it
                        // missing and the models say what it does. One that is not Rust
                        // (extern "C") is a call that leaves the language.
                        let symbol = typed_symbol(&name, &def_name).unwrap_or_else(|| def_name.clone());
                        callee = json!({"kind": "static", "func": name, "symbol": symbol});
                        if !has_rust_abi(def) {
                            callee["ffi"] = json!(true);
                        }
                    }
                    None if vals.is_empty() => {
                        // a call that cannot be resolved here and has no receiver
                        // (T::default()): there is no value to dispatch on, so it
                        // is a call of a function the models have to know
                        callee = json!({"kind": "static", "func": def_name, "symbol": def_name});
                    }
                    None => {
                        // a call that cannot be resolved here: through a type parameter. For a
                        // call of a function value (`f(v)` with `F: Fn(String)`) the callee is
                        // one of the closures of the crate that takes as many arguments.
                        let is_fn = matches!(def_name.as_str(), "std::ops::Fn::call" | "std::ops::FnMut::call_mut" | "std::ops::FnOnce::call_once");
                        let cands = if is_fn {
                            let tys: Vec<String> = match &fn_keys {
                                Some(k) => k.clone(),
                                None => vals.iter().skip(1).map(|v| self.f.locals[*v].ty.clone()).collect(),
                            };
                            self.closure_candidates(&tys)
                        } else {
                            self.candidates(&def_name)
                        };
                        let exact = if is_fn { None } else { self.exact_comparison_impls(&def_name, vals.first().copied(), vals.get(1).copied()) };
                        let cands = exact.clone().unwrap_or(cands);
                        callee = json!({"kind": "dynamic", "symbol": def_name, "candidates": cands});
                        // by_trait asks the merge of the crates (main.rs) to add every impl of the trait of the whole program; an exact
                        // answer is the impl of one type of this crate, which no other crate can add to, so it stays as it is
                        if !is_fn && exact.is_none() {
                            callee["by_trait"] = json!(true);
                            if let Some(t) = (self.cx.callee_trait)(def) {
                                callee["by_trait_def"] = json!(t);
                            }
                        }
                    }
                }
            }
            _ => {
                // a function pointer or a trait object: the callee is the value
                if let Some(f) = vals.first().copied() {
                    let _ = f;
                }
                let fv = self.operand(func, pos);
                vals.insert(0, fv);
            }
        }
        // a call to the code of the project that a macro of std makes is at the invocation (`assert_eq!`, `dbg!`)
        // (`vec![x; n]` too: its `from_elem` is std's, and clones with the `clone` of the project)
        // `bodies` are the functions of the crate being read (a crate of the workspace and a dependency are each read with their own), so a call
        // of a function of another crate through such a macro keeps its place in the macro's body: the extractor of that crate does not know it
        let from_elem = matches!(callee.get("symbol").and_then(Value::as_str), Some("std::vec::from_elem" | "std::vec::from_elem_global"));
        let to_project = from_elem || !fmt_impls.is_empty() || callee.get("func").and_then(Value::as_str).map_or(false, |f| self.cx.bodies.contains(f));
        let body = self.body.span.clone();
        let pos = &if to_project { self.cx.callsite_pos(pos, &span, &body) } else { pos.clone() };
        // the expression, and the call as written
        let expr = self.cx.expr_text(&span);
        self.cx.texts.add("expr", pos, expr.clone());
        self.cx.texts.call(pos, expr, vec![]);

        // an API of std that calls the closure it is given with what its receiver holds: what the
        // closure returns is one more thing that the result is made of (the model of the API moves
        // what its arguments hold to its result)
        if let Some(Value::String(sym)) = callee.get("symbol") {
            let sym = sym.clone();
            if let Some(r) = self.call_back(&sym, args, &vals, pos) {
                vals.push(r);
            }
        }
        let plain = dest.projection.is_empty() && !self.cells.contains(&dest.local);
        let d = if plain { self.var[dest.local] } else { self.new_local("", ret_ty.as_ref()) };
        for (i, func, sym, loads) in fmt_impls {
            if let Some(v) = vals.get(i).copied() {
                self.fmt_impl_call(&func, &sym, v, loads, pos);
            }
        }
        if !self.try_branch(&callee, &vals, d, pos) {
            self.emit("call", &[d], &vals, pos, json!({"callee": callee}));
        }
        if !plain {
            self.write_place(dest, d, pos);
        }
        // `drop(x)` ends the life of `x` in std's `mem::drop`, whose body is not here: the `Drop::drop` of the type and of what it holds
        // run at this call, as they run where a scope ends
        let drops = |c: &Value| ["symbol", "func"].iter().any(|k| c.get(*k).and_then(Value::as_str).is_some_and(|s| s == "std::mem::drop" || s.starts_with("std::mem::drop::<")));
        if drops(&callee) && args.len() == 1 && vals.len() == 1 {
            let before = self.f.blocks[self.cur].instrs.len();
            if let Operand::Move(place) | Operand::Copy(place) = &args[0] {
                self.drop_call(place, pos);
            }
            // the place gave no call (the drop glue looks at the type the compiler gives for the place): the type of the value that is
            // handed over says whose `Drop::drop` runs
            if self.f.blocks[self.cur].instrs.len() == before {
                let ty = self.f.locals[vals[0]].ty.clone();
                if let Some(name) = drop_impl_of(&self.cx.bodies, type_head(&ty)) {
                    let d = self.new_local("", None);
                    self.emit("call", &[d], &[vals[0]], pos, json!({"callee": {"kind": "static", "func": name, "symbol": "std::ops::Drop::drop"}}));
                }
            }
        }
        match target {
            Some(t) => self.jump(t),
            None => self.f.blocks[self.cur].term = Some(json!({"kind": "unreachable"})),
        }
    }

    /// `Try::branch` of a `Result` or an `Option` (what `?` calls) written out: `Ok.0` (`Some.0`) goes to `Continue.0` of the `ControlFlow`, and `Err.0`
    /// goes to `Err.0` of the residual that `Break.0` holds. The model of the call moves the taint with the path it has (`Ok.0`), and the code after the
    /// call reads `Continue.0` and `Break.0`, which a path that is not there does not reach. Returns whether it wrote the call out.
    fn try_branch(&mut self, callee: &Value, vals: &[usize], d: usize, pos: &Pos) -> bool {
        if callee.get("symbol").and_then(Value::as_str) != Some("std::ops::Try::branch") || vals.len() != 1 {
            return false;
        }
        let (ok, residual) = match self.f.locals[vals[0]].ty.as_str() {
            "std::result::Result" => ("Ok.0", Some(("Err.0", "std::result::Result"))),
            "std::option::Option" => ("Some.0", None),
            // default-ok: not a Result or an Option: the call stays a call, and the model of Try::branch says what it does
            _ => return false,
        };
        let r = vals[0];
        self.emit("alloc", &[d], &[], pos, json!({"type": "std::ops::ControlFlow", "class": "struct"}));
        let v = self.new_local("", None);
        self.emit("field_load", &[v], &[r], pos, json!({"field": ok}));
        self.emit("field_store", &[], &[d, v], pos, json!({"field": "Continue.0"}));
        if let Some((err, ty)) = residual {
            let e = self.new_local("", None);
            self.emit("field_load", &[e], &[r], pos, json!({"field": err}));
            let res = self.new_local("", None);
            self.emit("alloc", &[res], &[], pos, json!({"type": ty, "class": "struct"}));
            self.emit("field_store", &[], &[res, e], pos, json!({"field": err}));
            self.emit("field_store", &[], &[d, res], pos, json!({"field": "Break.0"}));
        }
        true
    }

    /// A formatting macro (`format!`, `println!`, `write!`, `panic!`, `dbg!`) does not call the `fmt` of what it formats: it wraps `&x` with
    /// `Argument::new_display::<T>(&x)` (or `new_debug`, `new_lower_hex`, ...), which holds the function pointer `<T as Display>::fmt`, and std
    /// calls it later, in code that is not lowered. `assert_eq!` does the same for both sides when it fails: `assert_failed::<T, U>(kind, &l, &r, ..)`
    /// turns them into `&dyn Debug`. When the impl is one of the crate, the call of it (the value, and a formatter that holds nothing) is written
    /// where the value is handed over. Returns, for each, the index of the argument that is the value, the impl and the symbol of the trait method.
    fn fmt_impls_of(&self, def_name: &str, inst: &Instance, gargs: &GenericArgs) -> Vec<(usize, String, String, usize)> {
        let tys: Vec<Ty> = gargs.0.iter().filter_map(|g| if let GenericArgKind::Type(t) = g { Some(*t) } else { None }).collect();
        if def_name == "std::panicking::assert_failed" {
            let mut out = Vec::new();
            for (i, t) in tys.iter().take(2).enumerate() {
                if let Some(f) = self.fmt_impl_of_type("Debug", t) {
                    out.push((i + 1, f, "std::fmt::Debug::fmt".to_string(), ref_depth(t)));
                }
            }
            return out;
        }
        let Some(kind) = def_name.strip_prefix("std::fmt::rt::Argument::new_") else { return vec![] };
        let tr = match kind {
            "display" => "Display",
            "debug" => "Debug",
            "octal" => "Octal",
            "lower_hex" => "LowerHex",
            "upper_hex" => "UpperHex",
            "binary" => "Binary",
            "pointer" => "Pointer",
            "lower_exp" => "LowerExp",
            "upper_exp" => "UpperExp",
            // default-ok: not a syntax kind: a constructor of std that is not one of the formatting traits
            _ => return vec![],
        };
        let sym = format!("std::fmt::{}::fmt", tr);
        let suffix = format!(" as std::fmt::{}>::fmt", tr);
        // the body of the wrapper, for this `T`, names the pointer
        let mut found: Vec<String> = match inst.body() {
            Some(body) => fns_named_by(&body).into_iter().filter(|n| n.ends_with(&suffix) && self.cx.bodies.contains(n)).collect(),
            None => vec![],
        };
        found.sort();
        found.dedup();
        if let [one] = found.as_slice() {
            return vec![(0, one.clone(), sym, 0)];
        }
        // `dbg!` formats `&tmp`: `T` is `&P`, whose impl is the one of std that forwards to the impl of `P`
        match tys.last().and_then(|t| self.fmt_impl_of_type(tr, t)) {
            Some(f) => vec![(0, f, sym, tys.last().map_or(0, ref_depth))],
            None => vec![],
        }
    }

    /// The impl of a formatting trait of the crate for a type, by the head of the type once the references are taken off (the smallest name
    /// when several impls share the head, as `drop_impl_of` does).
    fn fmt_impl_of_type(&self, tr: &str, ty: &Ty) -> Option<String> {
        let mut t = *ty;
        while let TyKind::RigidTy(RigidTy::Ref(_, inner, _)) = t.kind() {
            t = inner;
        }
        let TyKind::RigidTy(RigidTy::Adt(..)) = t.kind() else { return None };
        let id = type_id(&t);
        let want = type_head(&id).to_string();
        let table = self.cx.fmt_heads.get_or_init(|| {
            let mut names: Vec<&String> = self.cx.bodies.iter().filter(|n| n.starts_with('<')).collect();
            names.sort();
            let mut out: HashMap<(String, String), String> = HashMap::new();
            for n in names {
                let Some((slf, rest)) = n[1..].split_once(" as std::fmt::") else { continue };
                let Some(tr) = rest.strip_suffix(">::fmt") else { continue };
                // the smallest name wins: the names are in order
                out.entry((tr.to_string(), type_head(slf).to_string())).or_insert_with(|| n.clone());
            }
            out
        });
        table.get(&(tr.to_string(), want)).cloned()
    }

    /// The call of the `fmt` of `func` on `recv`, a pointer to a value that is behind `loads` more references than `fmt` takes (`&&P`, for the
    /// impl of `P`: the impl of std for `&P` forwards to it).
    fn fmt_impl_call(&mut self, func: &str, sym: &str, mut recv: usize, loads: usize, pos: &Pos) {
        // the type of what is read, so that the analysis knows it is a pointer: taken from the local that is read
        let mut ty = self.f.locals[recv].ty.clone();
        for _ in 0..loads {
            let d = self.new_local("", None);
            if let Some(inner) = ty.strip_prefix('&') {
                ty = inner.strip_prefix("mut ").unwrap_or(inner).to_string();
                self.f.locals[d].ty = ty.clone();
                if ty.starts_with('&') {
                    self.f.locals[d].class = "pointer";
                }
            }
            self.emit("load", &[d], &[recv], pos, json!({}));
            recv = d;
        }
        let f = self.new_local("", None);
        self.emit("const", &[f], &[], pos, json!({"const": {"kind": "nil"}}));
        let d = self.new_local("", None);
        self.emit("call", &[d], &[recv, f], pos, json!({"callee": {"kind": "static", "func": func, "symbol": sym}}));
    }

    /// The calls that the end of the life of a value makes: the `Drop::drop` of its type, and the ones of the values inside it that its drop
    /// glue drops after (see `drop_glue`).
    fn drop_call(&mut self, place: &Place, pos: &Pos) {
        let Ok(ty) = place.ty(self.body.locals()) else { return };
        let only = if place.projection.is_empty() { self.drop_variants.get(&self.cur).copied() } else { None };
        let mut path = Vec::new();
        self.drop_glue(place, ty, pos, &mut path, only);
    }

    /// The drop of `place` of the type `ty`: its own `Drop::drop` if it has one, then the drop of what it holds (the compiler's drop glue):
    /// the fields of a struct of the crate, the elements of an array and a slice, and what a `Box` points to; a `Vec`, an `Rc` and an `Arc`
    /// hold theirs behind a pointer, so the place of what they drop is the place of the container itself. `path` holds the types that are
    /// being looked into, so that a type that contains itself is looked into once.
    ///
    /// An enum of the crate (and `Option` and `Result`) and a tuple are looked into too, with two limits that keep the edges to calls that
    /// can run: the variants are the ones the value may hold where it is dropped (`dropvariant::drop_variants`: what the last write made, a match
    /// on the discriminant, a move out), and neither is looked into in a cleanup block (the drop of a temporary over a call that panics). A
    /// type that holds such a value behind a generic function of std (`mem::drop::<E>`) is not looked into: its body is not here. A type
    /// with a type parameter or an alias in it is left out: asking the compiler for the type of its fields stops it with an internal error
    /// when the alias cannot be normalized.
    fn drop_glue(&mut self, place: &Place, ty: Ty, pos: &Pos, path: &mut Vec<String>, only: Option<crate::dropvariant::Mask>) {
        const DEPTH: usize = 6;
        let key = format!("{}", ty);
        if path.len() >= DEPTH || path.contains(&key) {
            return;
        }
        self.drop_impl_call(place, &ty, pos);
        if !is_plain(&ty) {
            return;
        }
        path.push(key);
        match ty.kind() {
            TyKind::RigidTy(RigidTy::Adt(def, args)) => {
                let head = type_head(&type_id(&ty)).to_string();
                let container = matches!(head.as_str(), "std::vec::Vec" | "std::rc::Rc" | "std::sync::Arc");
                if def.is_box() {
                    if let Some(GenericArgKind::Type(t)) = args.0.first() {
                        let mut p = place.clone();
                        p.projection.push(ProjectionElem::Deref);
                        self.drop_glue(&p, *t, pos, path, None);
                    }
                } else if container {
                    for a in &args.0 {
                        if let GenericArgKind::Type(t) = a {
                            self.drop_glue(place, *t, pos, path, None);
                        }
                    }
                } else if (def.krate().is_local && matches!(def.kind(), AdtKind::Struct | AdtKind::Enum))
                    || matches!(head.as_str(), "std::option::Option" | "std::result::Result")
                {
                    let is_enum = matches!(def.kind(), AdtKind::Enum);
                    if is_enum && !self.normal.contains(&self.cur) {
                        path.pop();
                        return;
                    }
                    for (vpos, v) in def.variants_iter().enumerate() {
                        if only.is_some_and(|m| !crate::dropvariant::has(m, vpos)) {
                            continue;
                        }
                        for (i, f) in v.fields().iter().enumerate() {
                            let fty = rustc_public::CrateDefType::ty_with_args(f, &args);
                            let mut p = place.clone();
                            if is_enum {
                                p.projection.push(ProjectionElem::Downcast(v.idx()));
                            }
                            p.projection.push(ProjectionElem::Field(i, fty));
                            self.drop_glue(&p, fty, pos, path, None);
                        }
                    }
                }
            }
            // a tuple's drop in a cleanup block is also the one of a temporary that a call may panic over: no edge
            TyKind::RigidTy(RigidTy::Tuple(tys)) if self.normal.contains(&self.cur) => {
                for (i, t) in tys.iter().enumerate() {
                    let mut p = place.clone();
                    p.projection.push(ProjectionElem::Field(i, *t));
                    self.drop_glue(&p, *t, pos, path, None);
                }
            }
            TyKind::RigidTy(RigidTy::Array(t, _)) | TyKind::RigidTy(RigidTy::Slice(t)) => {
                let mut p = place.clone();
                p.projection.push(ProjectionElem::ConstantIndex { offset: 0, min_length: 1, from_end: false });
                self.drop_glue(&p, t, pos, path, None);
            }
            // default-ok: not a syntax kind: a type that holds nothing to drop (a pointer, a number, a closure, a function)
            _ => {}
        }
        path.pop();
    }

    /// The call of `<T as Drop>::drop(&mut place)` for a type of the crate that has one.
    fn drop_impl_call(&mut self, place: &Place, ty: &Ty, pos: &Pos) {
        let want = type_id(ty);
        let want = type_head(&want).to_string();
        let found = drop_impl_of(&self.cx.bodies, &want);
        let Some(name) = found else {
            // The impl of Drop is in the crate of the type. A type of another crate of the workspace (or a
            // dependency) has it there: the merge finds it among the functions of all the crates, and
            // leaves the call out when there is none (`drop_of` is the mark, and it is removed there).
            if let TyKind::RigidTy(RigidTy::Adt(def, _)) = ty.kind() {
                let krate = def.krate();
                if !krate.is_local && !crate::names::is_std_crate(&krate.name) {
                    let ptr = self.ref_place(place, pos);
                    let d = self.new_local("", None);
                    self.emit("call", &[d], &[ptr], pos, json!({"callee": {"kind": "dynamic", "symbol": "std::ops::Drop::drop", "drop_of": want}}));
                }
            }
            return;
        };
        let ptr = self.ref_place(place, pos);
        let d = self.new_local("", None);
        self.emit("call", &[d], &[ptr], pos, json!({"callee": {"kind": "static", "func": name.clone(), "symbol": "std::ops::Drop::drop"}}));
    }

    /// `receiver.api(closure)`: the call that std makes, of the closure with what the receiver
    /// holds (an element of an iterator, the value in an `Option` or a `Result`). Nothing in the code
    /// says it, and a model only moves taint from the arguments to the result. The closure is
    /// known by its type here, so it is called itself: not one of the closures that take as many
    /// arguments.
    fn call_back(&mut self, sym: &str, args: &[Operand], vals: &[usize], pos: &Pos) -> Option<usize> {
        // which field of the receiver is what the closure is given
        enum Held {
            Element,
            Field(&'static str),
        }
        let held = match sym {
            "std::iter::Iterator::for_each"
            | "std::iter::Iterator::map"
            | "std::iter::Iterator::filter"
            | "std::iter::Iterator::filter_map"
            | "std::iter::Iterator::flat_map"
            | "std::iter::Iterator::inspect"
            | "std::iter::Iterator::any"
            | "std::iter::Iterator::all"
            | "std::iter::Iterator::find"
            | "std::iter::Iterator::find_map"
            | "std::iter::Iterator::position"
            | "std::iter::Iterator::take_while"
            | "std::iter::Iterator::skip_while"
            | "std::iter::Iterator::map_while" => Held::Element,
            "std::option::Option::map" | "std::option::Option::and_then" | "std::option::Option::filter" | "std::option::Option::inspect" | "std::option::Option::is_some_and" => Held::Field("Some.0"),
            "std::result::Result::map" | "std::result::Result::and_then" | "std::result::Result::inspect" => Held::Field("Ok.0"),
            "std::result::Result::map_err" | "std::result::Result::inspect_err" | "std::result::Result::unwrap_or_else" => Held::Field("Err.0"),
            // default-ok: not a syntax kind: a table of the methods of std that call a closure: a method that is not in it is an ordinary call
            _ => return None,
        };
        if args.len() < 2 || vals.len() < 2 {
            return None;
        }
        let Ok(ct) = args[1].ty(self.body.locals()) else { return None };
        let TyKind::RigidTy(RigidTy::Closure(def, _)) = ct.kind() else { return None };
        let body = def.name();
        if !self.cx.bodies.contains(&body) {
            return None;
        }
        let recv = vals[0];
        let elem = match held {
            Held::Element => {
                let n = self.new_local("", None);
                self.emit("call", &[n], &[recv], pos, json!({"callee": {"kind": "static", "func": "std::iter::Iterator::next", "symbol": "std::iter::Iterator::next"}}));
                let e = self.new_local("", None);
                self.emit("field_load", &[e], &[n], pos, json!({"field": "Some.0"}));
                e
            }
            Held::Field(f) => {
                let e = self.new_local("", None);
                self.emit("field_load", &[e], &[recv], pos, json!({"field": f}));
                e
            }
        };
        let r = self.new_local("", None);
        self.emit("call", &[r], &[vals[1], elem], pos, json!({"callee": {"kind": "static", "func": body, "symbol": clean_symbol(&body)}}));
        // the APIs whose result is made of what the closure returns (the others use it up: a test, a visit)
        let makes = matches!(
            sym,
            "std::iter::Iterator::map"
                | "std::iter::Iterator::filter_map"
                | "std::iter::Iterator::flat_map"
                | "std::iter::Iterator::find_map"
                | "std::iter::Iterator::map_while"
                | "std::option::Option::map"
                | "std::option::Option::and_then"
                | "std::result::Result::map"
                | "std::result::Result::and_then"
                | "std::result::Result::map_err"
                | "std::result::Result::unwrap_or_else"
        );
        if makes {
            Some(r)
        } else {
            None
        }
    }

    /// The closures of the crate that take arguments of these types (a type that is not
    /// known matches any).
    fn closure_candidates(&self, tys: &[String]) -> Vec<String> {
        let mut out: Vec<String> = self
            .cx
            .closures
            .iter()
            .filter(|(_, mine)| mine.len() == tys.len() && mine.iter().zip(tys).all(|(a, b)| a.is_empty() || b.is_empty() || a == b))
            .map(|(name, _)| name.clone())
            .collect();
        out.sort();
        out
    }

    /// The impls that a comparison method (`PartialEq::eq`, `PartialOrd::lt`, `Ord::cmp` and the like) called through a type
    /// parameter can run, when the receiver is a type of this crate whose impl of the method is here: that impl alone. The call is
    /// unresolved because a parameter `T` is open (a derived `eq` of `Pair<T>`, whose field `Ign<T>` has its own `eq`), but the
    /// first argument of these methods is `Self` (by reference), so its type, which is known, says the impl. Taking every impl of
    /// the trait instead made a value flow through the body of each of them (a `PartialEq` that ignores a field was joined with
    /// the ones that compare it). The candidates are not widened by the merge of the crates (main.rs `link_across_crates`): by
    /// coherence no other crate has an impl of `PartialEq<Self>` (the one whose other operand has the type of the receiver) for a
    /// type of this one, besides the generic impls (which have no head type of the crate, and are not an exact answer: `None`). A
    /// downstream crate can write `impl PartialEq<Theirs> for Ours`: a call whose other operand is not of the receiver's type is
    /// not answered here. `None` too when the type is not known to be of this crate, or its
    /// impl of the method is not (a default method).
    fn exact_comparison_impls(&self, def_name: &str, recv: Option<usize>, rhs: Option<usize>) -> Option<Vec<String>> {
        const CMP: [&str; 8] = [
            "std::cmp::PartialEq::eq",
            "std::cmp::PartialEq::ne",
            "std::cmp::PartialOrd::partial_cmp",
            "std::cmp::PartialOrd::lt",
            "std::cmp::PartialOrd::le",
            "std::cmp::PartialOrd::gt",
            "std::cmp::PartialOrd::ge",
            "std::cmp::Ord::cmp",
        ];
        // the trait is named where it is defined (`core::cmp::PartialEq::eq`) or where it is used (`std::cmp::...`)
        let name = def_name.strip_prefix("core::").map(|r| format!("std::{}", r)).unwrap_or_else(|| def_name.to_string());
        if !CMP.contains(&name.as_str()) {
            return None;
        }
        let bare = |i: usize| {
            let mut t = self.f.locals[i].ty.clone();
            while let Some(r) = t.strip_prefix('&') {
                t = r.strip_prefix("mut ").unwrap_or(r).to_string();
            }
            t
        };
        let ty = bare(recv?);
        // `Rhs` is `Self` only when the other operand has the type of the receiver: a downstream crate can write `impl PartialEq<Theirs> for
        // Ours`, which a call with another `Rhs` can reach, so the answer is not exact then (`None`: by trait)
        if bare(rhs?) != ty {
            return None;
        }
        let t = ty.as_str();
        // a path of an ADT (the type id has no generic arguments); `T`, `impl Trait`, a tuple or a slice are none
        if !t.contains("::") || t.contains(|c: char| matches!(c, '<' | ' ' | '(' | '[')) {
            return None;
        }
        let suffix = format!(">::{}", name.rsplit("::").next()?);
        let mut out: Vec<String> = self
            .cx
            .bodies
            .iter()
            .filter(|n| n.starts_with('<') && n.ends_with(&suffix))
            .filter(|n| {
                let Some((slf, _)) = n[1..].split_once(" as ") else { return false };
                slf.split('<').next().unwrap_or(slf) == t && impl_of_trait(n, &suffix).map_or(false, |tr| same_trait(tr, name.rsplit_once("::").map_or("", |x| x.0)))
            })
            .cloned()
            .collect();
        out.sort();
        out.dedup();
        if out.is_empty() { None } else { Some(out) }
    }

    /// The implementations in this crate of a trait method named by its path: the
    /// `impl`s of the trait (named `<Type as path::Trait>::method`), and the body the trait
    /// itself has for the method (a default method). The trait is matched by its name:
    /// the path of the trait where it is defined (`core::iter::traits::iterator::Iterator`)
    /// is not the path of an `impl` (`std::iter::Iterator`).
    fn candidates(&self, def_name: &str) -> Vec<String> {
        let (trait_path, method) = match def_name.rsplit_once("::") {
            Some(x) => x,
            None => return vec![],
        };
        let suffix = format!(">::{}", method);
        let mut out: Vec<String> = self
            .cx
            .bodies
            .iter()
            .filter(|n| n.starts_with('<') && n.ends_with(&suffix) && impl_of_trait(n, &suffix).map_or(false, |t| same_trait(t, trait_path)))
            .cloned()
            .collect();
        // the default body of the method, which an impl that does not override it uses
        if self.cx.bodies.contains(def_name) {
            out.push(def_name.to_string());
        }
        out.sort();
        out.dedup();
        out
    }
}

/// The name of the field `i` of the environment of the closure `def`: the name of the closure (a path of Rust
/// names: it has no `/`, which the paths of the analysis use) and the number of the field.
pub(crate) fn closure_field(def: rustc_public::ty::ClosureDef, i: usize) -> String {
    format!("{}.{}", def.name(), i)
}

/// A type without its generic arguments: the path an impl is named by. A type declared in a method of an impl has a path that starts with
/// `<` (`<a::C as a::T>::run::Gd<'_, X>`), so cutting at the first `<` leaves "" for all of them and two such types of one file (the `Gd` of two
/// methods) were taken for one: the impl of the wrong one was called. Only the arguments at the end are cut.
pub(crate) fn type_head(ty: &str) -> &str {
    if !ty.ends_with('>') {
        return ty;
    }
    let b = ty.as_bytes();
    let mut depth = 0usize;
    for i in (0..b.len()).rev() {
        match b[i] {
            // the `>` of `->` (a function pointer type in the arguments) is not a bracket
            b'>' if i > 0 && b[i - 1] == b'-' => {}
            b'>' => depth += 1,
            b'<' => {
                // a `<` with no `>` after it (`<T as A>::f ->` read from the end) is not the head of arguments
                let Some(d) = depth.checked_sub(1) else { return ty };
                depth = d;
                if depth == 0 {
                    return &ty[..i];
                }
            }
            // default-ok: not a syntax kind: a scan of the characters of a type name
            _ => {}
        }
    }
    ty
}

/// The name of the `Drop::drop` impl of a type of the crate, by the head of its type (`want`: the type up to its first `<`). Several impls can share
/// the head (the types declared inside different functions all have the head ""), and `bodies` is a `HashSet`, whose order changes from one run to the
/// next: the first match of its order made the call go to another impl each time (the extra edges of the Rust combos were 5505 to 5507 from run to run).
/// The smallest name is taken, as `link_across_crates` takes the first of the sorted names, so the same input gives the same call.
fn drop_impl_of(bodies: &HashSet<String>, want: &str) -> Option<String> {
    const TAIL: &str = " as std::ops::Drop>::drop";
    bodies
        .iter()
        .filter(|n| n.starts_with('<') && n.ends_with(TAIL))
        .filter(|n| {
            let inner = &n[1..n.len() - TAIL.len()];
            type_head(inner) == want
        })
        .min()
        .cloned()
}

/// The ID of the function of the closure `def`, if its body is in the stream (`bodies`: the names of the functions that are lowered): the
/// name that `closure_field` and the calls of the closure use, and the ID of its function (`main.rs`: the name of its `CrateItem`).
pub(crate) fn closure_func(bodies: &HashSet<String>, def: rustc_public::ty::ClosureDef) -> Option<String> {
    let name = def.name();
    bodies.contains(&name).then_some(name)
}

/// The name of the upvar `i` of the coroutine `def` (an `async` block, or the future of an `async fn`): like a
/// closure's, the name of its body and the number of the field.
pub(crate) fn coroutine_field(def: rustc_public::ty::CoroutineDef, i: usize) -> String {
    format!("{}.{}", def.name(), i)
}

/// The path of the trait of an `impl` function named `<Type as path::Trait<A>>::method`, without its
/// generic arguments.
pub(crate) fn impl_of_trait<'a>(name: &'a str, suffix: &str) -> Option<&'a str> {
    let inner = name.strip_suffix(suffix)?;
    let (_, tr) = inner.split_once(" as ")?;
    Some(tr.split('<').next().unwrap_or(tr))
}

/// Whether the trait that an `impl` is of (its path) is the trait a call names. The paths of a
/// trait of the crates are compared whole (two traits of the same name in two modules are two
/// traits). A trait of std is written differently where it is defined (`core::iter::traits::iterator::Iterator`)
/// and where it is used (`std::iter::Iterator`): those are the same when the name and the module
/// that std puts it in are (`std::fmt::Write` is not `std::io::Write`).
pub(crate) fn same_trait(impl_trait: &str, called: &str) -> bool {
    fn norm(p: &str) -> String {
        match p.strip_prefix("core::").or_else(|| p.strip_prefix("alloc::")) {
            Some(r) => format!("std::{}", r),
            None => p.to_string(),
        }
    }
    let (a, b) = (norm(impl_trait), norm(called));
    if a == b {
        return true;
    }
    let (sa, sb): (Vec<&str>, Vec<&str>) = (a.split("::").collect(), b.split("::").collect());
    // a trait that its crate re-exports at the root (`pub use handlers::modal::Server`) is named by the
    // root path (`app::Server`) in a crate that uses it, and by where it is defined in the impls of its
    // own crate: the same crate, the same name, and one of them is the root path
    if sa[0] != "std" && sa[0] == sb[0] && sa.last() == sb.last() && (sa.len() == 2 || sb.len() == 2) {
        return true;
    }
    sa.len() > 2 && sb.len() > 2 && sa[0] == "std" && sb[0] == "std" && sa[1] == sb[1] && sa.last() == sb.last()
}

/// Whether the function is called with the ABI of Rust: one that is not is a
/// foreign function (`extern "C"`).
pub(crate) fn has_rust_abi(def: FnDef) -> bool {
    matches!(
        def.fn_sig().skip_binder().abi,
        Abi::Rust | Abi::RustCall | Abi::RustCold | Abi::RustPreserveNone | Abi::RustTail | Abi::RustInvalid | Abi::Custom | Abi::LlvmIntrinsic
    )
}

/// The elements that get a cell of their own: an index below it that is a constant, in an array that is not longer than it (the
/// bound of Go and Dart, internal/frontend/goir/elem.go). A fixed number, so that the result does not depend on the order of the work.
const MAX_FIXED_ELEM: u64 = 8;

/// The locals that hold a constant `usize` and are assigned once in the body: the constant of each. `a[1]` indexes by a temporary
/// that the compiler makes (`_5 = const 1_usize`); a local that is assigned twice (a loop counter) is not a constant.
///
/// A write is counted only where the MIR names the local as the destination of an Assign statement or of a Call. A write through a
/// `&mut` to the local (`let r = &mut i; *r = 2;`) is not counted: the Assign there has `*r` as its destination, and to find that it
/// reaches `i` this function would need the points-to of the body, which the lowering does not have at this point. The local that
/// `a[1]` indexes by is a temporary of the compiler that nothing borrows, so the case is for a user's variable that is given a
/// constant, borrowed mutably and then used as an index: there the cell of the element that the constant names may be the wrong one.
fn const_index_locals(body: &Body) -> HashMap<usize, u64> {
    let mut assigns: HashMap<usize, usize> = HashMap::new();
    let mut out = HashMap::new();
    for bb in &body.blocks {
        for st in &bb.statements {
            let StatementKind::Assign(dest, rv) = &st.kind else { continue };
            *assigns.entry(dest.local).or_default() += 1;
            if let (true, Rvalue::Use(Operand::Constant(c), _)) = (dest.projection.is_empty(), rv) {
                if let Some(k) = const_usize(&c.const_) {
                    out.insert(dest.local, k);
                }
            }
        }
        if let TerminatorKind::Call { destination, .. } = &bb.terminator.kind {
            *assigns.entry(destination.local).or_default() += 1;
        }
    }
    out.retain(|l, _| assigns.get(l) == Some(&1));
    out
}

/// The value of a constant of type `usize`.
fn const_usize(c: &MirConst) -> Option<u64> {
    if !matches!(c.ty().kind(), TyKind::RigidTy(RigidTy::Uint(UintTy::Usize))) {
        return None;
    }
    match c.kind() {
        ConstantKind::Allocated(alloc) => bytes_u64(&alloc.bytes),
        // default-ok: not a syntax kind: a constant that is not evaluated has no value here
        _ => None,
    }
}

fn bytes_u64(bytes: &[Option<u8>]) -> Option<u64> {
    let bytes: Vec<u8> = bytes.iter().filter_map(|b| *b).collect();
    if bytes.is_empty() || bytes.len() > 8 {
        return None;
    }
    let mut v: u64 = 0;
    for (i, b) in bytes.iter().enumerate() {
        v |= (*b as u64) << (8 * i);
    }
    Some(v)
}

/// The length of an array type, when it is a number (not a const parameter `N`).
fn array_len(t: &Ty) -> Option<u64> {
    let TyKind::RigidTy(RigidTy::Array(_, len)) = t.kind() else { return None };
    match len.kind() {
        TyConstKind::Value(_, alloc) => bytes_u64(&alloc.bytes),
        TyConstKind::ZSTValue(_) => Some(0),
        // default-ok: not a syntax kind: a length that is a parameter or is not evaluated is not known
        _ => None,
    }
}

/// The element that a `ConstantIndex` names (`[first, .., last]`): `offset`, or `offset` from the end of an array whose length is known;
/// the end of a slice is not known.
fn constant_index_k(container: &Ty, offset: u64, from_end: bool) -> Option<u64> {
    if !from_end {
        return Some(offset);
    }
    array_len(container)?.checked_sub(offset)
}

/// `Instr.Index` of an access to the element `k` of the array or slice of type `container`: k+1 for a constant below
/// `MAX_FIXED_ELEM` in an array that is not longer than it, 0 (any element) for the rest.
fn elem_number(container: &Ty, k: Option<u64>) -> usize {
    match k {
        Some(k) if k < MAX_FIXED_ELEM && array_len(container).map_or(true, |n| n <= MAX_FIXED_ELEM) => k as usize + 1,
        // default-ok: not a syntax kind: an index that is not a constant, or is beyond the bound, is any element
        _ => 0,
    }
}

/// `extra` with the number of the element of an index access (`Instr.Index`), when it names one.
fn with_index(mut extra: Value, elem: usize) -> Value {
    if elem > 0 {
        extra["index"] = json!(elem);
    }
    extra
}

/// Whether a place of the body slices an array or a slice (`let [a, rest @ ..] = arr`).
fn slices_an_array(body: &Body) -> bool {
    use rustc_public::mir::visit::{Location, MirVisitor, PlaceContext};
    struct V(bool);
    impl MirVisitor for V {
        fn visit_place(&mut self, place: &Place, ptx: PlaceContext, loc: Location) {
            if place.projection.iter().any(|e| matches!(e, ProjectionElem::Subslice { .. })) {
                self.0 = true;
            }
            self.super_place(place, ptx, loc);
        }
    }
    let mut v = V(false);
    v.visit_body(body);
    v.0
}

/// The locals that hold `discriminant(_e)` of a local enum `_e` that has a cell, assigned once in the body: the enum local for each.
fn discr_of_cells(body: &Body, cells: &HashSet<usize>) -> HashMap<usize, usize> {
    let mut assigns: HashMap<usize, usize> = HashMap::new();
    let mut out = HashMap::new();
    for bb in &body.blocks {
        for st in &bb.statements {
            let StatementKind::Assign(dest, rv) = &st.kind else { continue };
            *assigns.entry(dest.local).or_default() += 1;
            let Rvalue::Discriminant(p) = rv else { continue };
            if dest.projection.is_empty() && p.projection.is_empty() && cells.contains(&p.local) {
                if let TyKind::RigidTy(RigidTy::Adt(def, _)) = body.locals()[p.local].ty.kind() {
                    if matches!(def.kind(), AdtKind::Enum) {
                        out.insert(dest.local, p.local);
                    }
                }
            }
        }
    }
    out.retain(|d, _| assigns.get(d) == Some(&1));
    out
}

/// The blocks that only the edge of a branch on a `bool` local reaches: the local, and the value it has there (`switchInt(_3) -> [0: bb4, otherwise: bb5]`
/// makes bb4 `(3, false)` and bb5 `(3, true)`), if no other edge (a goto, an unwind) reaches them.
fn bool_guards(body: &Body) -> HashMap<usize, (usize, bool)> {
    let mut preds: HashMap<usize, usize> = HashMap::new();
    for bb in &body.blocks {
        for t in bb.terminator.successors() {
            *preds.entry(t).or_default() += 1;
        }
    }
    let mut out = HashMap::new();
    for bb in &body.blocks {
        let TerminatorKind::SwitchInt { discr: Operand::Copy(p) | Operand::Move(p), targets } = &bb.terminator.kind else { continue };
        if !p.projection.is_empty() || !matches!(body.locals()[p.local].ty.kind(), TyKind::RigidTy(RigidTy::Bool)) {
            continue;
        }
        let branches: Vec<(u128, usize)> = targets.branches().collect();
        let [(0, zero)] = branches[..] else { continue };
        let other = targets.otherwise();
        if zero != other && preds.get(&zero) == Some(&1) && preds.get(&other) == Some(&1) {
            out.insert(zero, (p.local, false));
            out.insert(other, (p.local, true));
        }
    }
    out
}

/// Whether the type is a reference (shared or `&mut`) to a trait object that has `std::fmt::<tr>` among its traits. What decides it is
/// which `fmt` the coercion makes reachable: `&dyn Debug + Send` and `&mut dyn Debug` call the same `Debug::fmt` as `&dyn Debug`, and a
/// formatting macro reads any of them, so a trait object is not required to have that trait alone. Only a `Trait` predicate names the
/// principal trait: an auto trait (`Send`) is an `AutoTrait` predicate and a projection (`Item = u8`) is a `Projection`, and neither
/// counts. The whole list is searched, so that this does not rely on where rustc puts the principal trait in it.
fn is_ref_to_dyn(t: &Ty, tr: &str) -> bool {
    let TyKind::RigidTy(RigidTy::Ref(_, inner, _)) = t.kind() else { return false };
    let TyKind::RigidTy(RigidTy::Dynamic(preds, ..)) = inner.kind() else { return false };
    preds.iter().any(|p| match &p.value {
        ExistentialPredicate::Trait(tref) => {
            let n = tref.def_id.name();
            n == format!("std::fmt::{}", tr) || n == format!("core::fmt::{}", tr)
        }
        // default-ok: not a syntax kind: a projection or an auto trait does not name the trait
        _ => false,
    })
}

/// The value of a constant of type `bool`.
fn const_bool(c: &ConstOperand) -> Option<bool> {
    if !matches!(c.ty().kind(), TyKind::RigidTy(RigidTy::Bool)) {
        return None;
    }
    match c.const_.kind() {
        ConstantKind::Allocated(alloc) => alloc.bytes.first().copied().flatten().map(|b| b != 0),
        // default-ok: not a syntax kind: a constant that is not evaluated has no value here: it stays a constant
        _ => None,
    }
}

/// Whether the body is the body of a closure: its first parameter is the closure (or a
/// reference to it). (The body of an `async` block is named like one, and is a coroutine.)
pub fn is_closure_body(body: &Body) -> bool {
    let Some(first) = body.arg_locals().first() else { return false };
    let t = match first.ty.kind() {
        TyKind::RigidTy(RigidTy::Ref(_, inner, _)) => inner,
        // default-ok: not a syntax kind: the type of the first parameter
        _ => first.ty,
    };
    matches!(t.kind(), TyKind::RigidTy(RigidTy::Closure(..)))
}

/// The static a constant points to: `&STATIC` is a pointer constant whose
/// allocation is the static's.
fn static_of(ty: &Ty, alloc: &Allocation) -> Option<String> {
    if !matches!(ty.kind(), TyKind::RigidTy(RigidTy::Ref(..)) | TyKind::RigidTy(RigidTy::RawPtr(..))) {
        return None;
    }
    let (_, prov) = alloc.provenance.ptrs.first()?;
    match rustc_public::mir::alloc::GlobalAlloc::from(prov.0) {
        rustc_public::mir::alloc::GlobalAlloc::Static(def) => Some(def.name()),
        // default-ok: not a syntax kind: an allocation that is not a static is not a static
        _ => None,
    }
}

/// A constant of a type, from its bytes.
fn const_of(ty: &Ty, alloc: &Allocation) -> Value {
    let bytes: Vec<u8> = alloc.bytes.iter().filter_map(|b| *b).collect();
    match ty.kind() {
        TyKind::RigidTy(RigidTy::Bool) => json!({"kind": "bool", "value": (bytes.first().copied().unwrap_or(0) != 0).to_string()}),
        TyKind::RigidTy(RigidTy::Uint(_)) | TyKind::RigidTy(RigidTy::Char) => {
            let mut v: u128 = 0;
            for (i, b) in bytes.iter().take(16).enumerate() {
                v |= (*b as u128) << (8 * i);
            }
            json!({"kind": "int", "value": v.to_string()})
        }
        TyKind::RigidTy(RigidTy::Int(_)) => {
            let n = bytes.len().min(16);
            let mut v: u128 = 0;
            for (i, b) in bytes.iter().take(16).enumerate() {
                v |= (*b as u128) << (8 * i);
            }
            let shift = 128 - 8 * n as u32;
            let s = if n == 0 { 0 } else { ((v << shift) as i128) >> shift };
            json!({"kind": "int", "value": s.to_string()})
        }
        TyKind::RigidTy(RigidTy::Ref(_, t, _)) if matches!(t.kind(), TyKind::RigidTy(RigidTy::Str)) => {
            // &str: the bytes are in the allocation the pointer points to
            if let Some((_, prov)) = alloc.provenance.ptrs.first() {
                if let rustc_public::mir::alloc::GlobalAlloc::Memory(a) = rustc_public::mir::alloc::GlobalAlloc::from(prov.0) {
                    if let Ok(b) = a.raw_bytes() {
                        return json!({"kind": "string", "value": String::from_utf8_lossy(&b).to_string()});
                    }
                }
            }
            json!({"kind": "string", "value": ""})
        }
        _ => json!({"kind": "nil"}),
    }
}

/// `Instance::resolve`, which rustc aborts on (an internal error) for the calls
/// of a generic function that is analysed as written, when a generic argument
/// is a const parameter or a bound const (`[T; N]`, `Foo<N>`): rustc cannot
/// find it in the parameter environment of the function. Such a call is as
/// unresolved as one through a type parameter: `None`. (A panic here is not caught: it leaves the
/// queries of rustc active, and the compiler then aborts at the end. Only what is read after the queries are
/// done is guarded: `guarded` of main.rs)
/// The name of the definition that an instance runs, when it is code of a crate that is not the
/// standard library (the instance's own name has the type arguments, which no function is named by).
pub fn definition_name(i: &Instance) -> Option<String> {
    if !matches!(i.kind, InstanceKind::Item) {
        return None;
    }
    let krate = i.def.krate();
    if crate::names::is_std_crate(&krate.name) {
        return None;
    }
    Some(crate::names::def_name(&i.def))
}

pub fn resolve(def: FnDef, args: &GenericArgs) -> Option<Instance> {
    if args.0.iter().any(has_open_const) {
        return None;
    }
    Instance::resolve(def, args).ok()
}

/// Whether a generic argument holds a const that is not a value yet.
fn has_open_const(a: &GenericArgKind) -> bool {
    match a {
        GenericArgKind::Const(c) => !matches!(c.kind(), TyConstKind::Value(..) | TyConstKind::ZSTValue(..)),
        GenericArgKind::Type(t) => ty_has_open_const(t),
        // default-ok: not a syntax kind: a predicate over generic arguments: a lifetime has no const
        _ => false,
    }
}

/// A type that has a const argument that is not a value: an array `[T; N]`, or a generic
/// type applied to one.
fn ty_has_open_const(t: &Ty) -> bool {
    match t.kind() {
        TyKind::RigidTy(RigidTy::Array(inner, len)) => !matches!(len.kind(), TyConstKind::Value(..) | TyConstKind::ZSTValue(..)) || ty_has_open_const(&inner),
        TyKind::RigidTy(RigidTy::Adt(_, args)) => args.0.iter().any(has_open_const),
        TyKind::RigidTy(RigidTy::Ref(_, inner, _)) | TyKind::RigidTy(RigidTy::Slice(inner)) => ty_has_open_const(&inner),
        // default-ok: not a syntax kind: a predicate over types: a type that is not listed has no const argument
        _ => false,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    // a line that starts with a full-width space (U+3000, three bytes) in the middle of a statement
    // made the slice panic, and with it the extraction of the whole crate
    fn lines(text: &str) -> Vec<String> {
        text.lines().map(|l| l.to_string()).collect()
    }

    #[test]
    fn clean_symbol_drops_the_generics_and_names_core_as_std() {
        assert_eq!(clean_symbol("core::option::Option::<T>::unwrap"), "std::option::Option::unwrap");
        assert_eq!(clean_symbol("alloc::vec::Vec::<u8, A>::push"), "std::vec::Vec::push");
        assert_eq!(clean_symbol("crate_a::util::run"), "crate_a::util::run");
        // an impl is named as it is
        assert_eq!(clean_symbol("<W<T> as Tr>::m"), "<W<T> as Tr>::m");
        assert_eq!(clean_symbol("a::f::<Vec<u8>>::g"), "a::f::g");
    }

    #[test]
    fn snippet_takes_the_lines_and_removes_the_common_indent() {
        let l = lines("fn f() {\n    if x {\n        y();\n    }\n}");
        assert_eq!(snippet(&l, 2, 4), "if x {\n    y();\n}");
        assert_eq!(snippet(&l, 0, 2), "");
        assert_eq!(snippet(&l, 9, 10), "");
        // at most twelve lines
        let long = lines(&(0..30).map(|i| format!("l{}", i)).collect::<Vec<_>>().join("\n"));
        assert_eq!(snippet(&long, 1, 30).lines().count(), 12);
    }

    #[test]
    fn fn_keyword_is_found_below_the_qualifiers_that_have_lines_of_their_own() {
        let l = lines("extern \"C\"\nfn twice(x: i32) -> i32 {\n}\npub fn one() {}\nunsafe extern \"C\"\nfn read() {}\nconst X: u8 = {\n    fn g() {}\n    1\n};");
        assert_eq!(fn_keyword_after_qualifiers(&l, 1, 1, 3), Some((2, 1)));
        assert_eq!(fn_keyword_after_qualifiers(&l, 4, 1, 4), Some((4, 5)));
        assert_eq!(fn_keyword_after_qualifiers(&l, 5, 1, 6), Some((6, 1)));
        assert_eq!(fn_keyword_after_qualifiers(&l, 7, 1, 10), None);
    }

    #[test]
    fn the_method_called_last_is_found_on_the_line_of_its_name() {
        let l = lines("    let _r = (D { id: 12 })\n        .get(true);\n    let s = (D { id: 13 }).get(false);\n    a.b(x.get(1))\n      .get::<u8>(2);");
        assert_eq!(last_method_name(&l, 1, 14, 2, 19, "get"), Some((2, 10)));
        assert_eq!(last_method_name(&l, 3, 13, 3, 38, "get"), Some((3, 28)));
        // a call of the same name inside the arguments is not the one the span calls last
        assert_eq!(last_method_name(&l, 4, 5, 5, 20, "get"), Some((5, 8)));
        assert_eq!(last_method_name(&l, 4, 5, 4, 17, "get"), None);
        assert_eq!(last_method_name(&l, 1, 14, 2, 19, "put"), None);
    }

    #[test]
    fn cond_of_finds_the_condition_of_an_if_or_a_while() {
        let l = lines("    if a && b {\n    } else if c {\n    while let Some(x) = it.next() {\n    let y = 1;");
        assert_eq!(cond_of(&l, 1), "a && b");
        assert_eq!(cond_of(&l, 2), "c");
        assert_eq!(cond_of(&l, 3), "Some(x) = it.next()");
        assert_eq!(cond_of(&l, 4), "");
        assert_eq!(cond_of(&l, 0), "");
        assert_eq!(cond_of(&l, 99), "");
    }

    #[test]
    fn span_text_joins_the_lines_of_a_span() {
        let l = lines("let v = f(\n    a,\n    b,\n);");
        assert_eq!(span_text(&l, 1, 9, 4, 2), "f( a, b, )");
        assert_eq!(span_text(&l, 1, 9, 1, 12), "f(");
        assert_eq!(span_text(&l, 0, 1, 1, 1), "");
        assert_eq!(span_text(&l, 1, 1, 9, 1), "");
        // a column past the end, and characters that are wider than a byte
        let w = lines("let s = \"日本語\";");
        assert_eq!(span_text(&w, 1, 10, 1, 13), "日本語");
        assert_eq!(span_text(&w, 1, 10, 1, 99), "日本語\";");
    }

    // two traits of the same name in two modules are two traits
    #[test]
    fn traits_are_compared_by_path() {
        assert!(!same_trait("app::queue::Handler", "app::http::Handler"));
        assert!(same_trait("app::http::Handler", "app::http::Handler"));
        // a trait that the crate re-exports at its root
        assert!(same_trait("app::http::modal::Server", "app::Server"));
        assert!(same_trait("app::Server", "app::http::modal::Server"));
        assert!(!same_trait("app::http::modal::Server", "other::Server"));
        assert!(!same_trait("app::http::Server", "app::Handler"));
        assert!(same_trait("core::iter::traits::iterator::Iterator", "std::iter::Iterator"));
        assert!(!same_trait("core::fmt::Write", "std::io::Write"));
        assert!(same_trait("std::io::Write", "std::io::Write"));
    }

    #[test]
    fn snippet_does_not_cut_a_character() {
        let lines: Vec<String> = vec!["    foo(".to_string(), "\u{3000}\u{3000}bar,".to_string(), "    );".to_string()];
        let s = snippet(&lines, 1, 3);
        assert!(s.contains("bar,"), "{}", s);
    }
}

/// The functions that a body names as values (the constants of the type of a function).
pub fn fns_named_by(body: &Body) -> Vec<String> {
    use rustc_public::mir::visit::{Location, MirVisitor};
    struct V(Vec<String>);
    impl MirVisitor for V {
        fn visit_mir_const(&mut self, c: &MirConst, loc: Location) {
            if let TyKind::RigidTy(RigidTy::FnDef(def, args)) = c.ty().kind() {
                let name = resolve(def, &args).map(|i| definition_name(&i).unwrap_or_else(|| i.name())).unwrap_or_else(|| crate::names::def_name(&def));
                if !self.0.contains(&name) {
                    self.0.push(name);
                }
            }
            self.super_mir_const(c, loc);
        }
    }
    let mut v = V(Vec::new());
    v.visit_body(body);
    v.0
}

#[cfg(test)]
mod typed_symbol_tests {
    use super::typed_symbol;

    const INTO_ITER: &str = "std::iter::IntoIterator::into_iter";

    fn typed(recv: &str) -> Option<String> {
        typed_symbol(&format!("<{} as std::iter::IntoIterator>::into_iter", recv), INTO_ITER)
    }

    #[test]
    fn a_mut_receiver_has_a_typed_symbol_and_the_others_keep_the_path_of_the_trait() {
        let t = |s: &str| Some(format!("<{} as std::iter::IntoIterator>::into_iter", s));
        assert_eq!(typed("&mut std::vec::Vec<zoo::Boxed>"), t("&mut std::vec::Vec"));
        assert_eq!(typed("&'a mut std::vec::Vec<zoo::Boxed>"), t("&mut std::vec::Vec"));
        assert_eq!(typed("&mut [zoo::Boxed]"), t("&mut [_]"));
        assert_eq!(typed("&mut std::collections::VecDeque<u8>"), t("&mut std::collections::VecDeque"));
        assert_eq!(typed("&mut std::collections::HashMap<K, V>"), t("&mut std::collections::HashMap"));
        assert_eq!(typed("std::slice::IterMut<'_, zoo::Boxed>"), t("std::slice::IterMut"));
        assert_eq!(typed("std::collections::hash_map::ValuesMut<'_, K, V>"), t("std::collections::hash_map::ValuesMut"));
        // a shared reference and a value: the path of the trait
        assert_eq!(typed("&mut [zoo::Boxed; 1]"), t("&mut [_; _]"));
        assert_eq!(typed("&std::vec::Vec<zoo::Boxed>"), None);
        assert_eq!(typed("&[zoo::Boxed]"), None);
        assert_eq!(typed("&[zoo::Boxed; 1]"), None);
        assert_eq!(typed("&'a [zoo::Boxed]"), None);
        assert_eq!(typed("std::vec::Vec<zoo::Boxed>"), None);
        assert_eq!(typed("std::slice::Iter<'_, zoo::Boxed>"), None);
    }

    // the impls of the standard library that name the impl block, not the receiver first
    #[test]
    fn a_slice_and_an_array_are_read_from_the_name_of_the_impl_block() {
        let imp = |p: &str, r: &str| typed_symbol(&format!("{}::<impl std::iter::IntoIterator for {}>::into_iter", p, r), INTO_ITER);
        let t = |s: &str| Some(format!("<{} as std::iter::IntoIterator>::into_iter", s));
        assert_eq!(imp("core::slice::iter", "&mut [zoo::Boxed]"), t("&mut [_]"));
        assert_eq!(imp("std::array", "&mut [zoo::Boxed; 1]"), t("&mut [_; _]"));
        assert_eq!(imp("core::slice::iter", "&'a mut [zoo::Boxed]"), t("&mut [_]"));
        // a shared reference keeps the path of the trait, in this form too
        assert_eq!(imp("core::slice::iter", "&[zoo::Boxed]"), None);
        assert_eq!(imp("std::array", "&[zoo::Boxed; 1]"), None);
        assert_eq!(imp("std::array", "[zoo::Boxed; 1]"), None);
        assert_eq!(imp("core::slice::iter", "&'a [zoo::Boxed]"), None);
    }

    #[test]
    fn only_into_iter_is_typed() {
        let f = "<&mut std::vec::Vec<u8> as std::iter::IntoIterator>::into_iter";
        assert_eq!(typed_symbol(f, "std::iter::Iterator::next"), None);
        assert_eq!(typed_symbol("std::vec::Vec::len", INTO_ITER), None);
    }

    #[test]
    fn the_clone_of_an_arc_or_an_rc_is_typed_and_no_other() {
        let clone = "std::clone::Clone::clone";
        assert_eq!(typed_symbol("<std::sync::Arc<T> as std::clone::Clone>::clone", clone), Some("std::sync::Arc::clone".to_string()));
        assert_eq!(typed_symbol("<alloc::rc::Rc<T> as core::clone::Clone>::clone", clone), Some("std::rc::Rc::clone".to_string()));
        assert_eq!(typed_symbol("<std::vec::Vec<T> as std::clone::Clone>::clone", clone), None);
        // the name of an impl block
        assert_eq!(typed_symbol("alloc::sync::<impl core::clone::Clone for alloc::sync::Arc<T, A>>::clone", clone), Some("std::sync::Arc::clone".to_string()));
        assert_eq!(typed_symbol("alloc::rc::<impl core::clone::Clone for alloc::rc::Rc<T, A>>::clone", clone), Some("std::rc::Rc::clone".to_string()));
        assert_eq!(typed_symbol("alloc::vec::<impl core::clone::Clone for alloc::vec::Vec<T, A>>::clone", clone), None);
        assert_eq!(typed_symbol("alloc::sync::<impl core::clone::Clone for alloc::sync::Weak<T, A>>::clone", clone), None);
        assert_eq!(typed_symbol("<std::option::Option<std::sync::Arc<T>> as std::clone::Clone>::clone", clone), None);
    }
}

#[cfg(test)]
mod drop_impl_tests {
    use super::drop_impl_of;
    use std::collections::HashSet;

    const NAMES: [&str; 5] = [
        "<<a::fixture::CtxImplSC as a::fixture::CtxRunnerSC>::run::Gd<'_, T> as std::ops::Drop>::drop",
        "<<a::fixture::CtxImplC as a::fixture::CtxRunnerC>::run::Gd<'_, T> as std::ops::Drop>::drop",
        "<<a::fixture::CtxImplI as a::fixture::CtxRunnerI>::run::Gd<'_, T> as std::ops::Drop>::drop",
        "<a::Guard as std::ops::Drop>::drop",
        "<a::Guard<u8> as std::ops::Drop>::drop",
    ];

    // the impls that share the head of the type are told apart by the order of the names, not by the order of a HashSet (which changes from run to run)
    #[test]
    fn the_same_impl_is_chosen_whatever_the_order_of_the_set() {
        let want = "a::Guard";
        let mut seen = HashSet::new();
        for rot in 0..NAMES.len() {
            let set: HashSet<String> = NAMES.iter().cycle().skip(rot).take(NAMES.len()).map(|s| s.to_string()).collect();
            seen.insert(drop_impl_of(&set, want));
        }
        assert_eq!(seen.len(), 1);
        assert_eq!(seen.into_iter().next().unwrap().as_deref(), Some(NAMES[3]));
    }

    #[test]
    fn types_declared_in_methods_are_told_apart_by_their_path() {
        let set: HashSet<String> = NAMES.iter().map(|s| s.to_string()).collect();
        let want = "<a::fixture::CtxImplI as a::fixture::CtxRunnerI>::run::Gd";
        assert_eq!(drop_impl_of(&set, want).as_deref(), Some(NAMES[2]));
        let want = "<a::fixture::CtxImplSC as a::fixture::CtxRunnerSC>::run::Gd";
        assert_eq!(drop_impl_of(&set, want).as_deref(), Some(NAMES[0]));
    }

    #[test]
    fn type_head_cuts_only_the_arguments_at_the_end() {
        use super::type_head;
        assert_eq!(type_head("a::Guard"), "a::Guard");
        assert_eq!(type_head("a::Guard<'_, T>"), "a::Guard");
        assert_eq!(type_head("<a::C as a::T>::run::Gd<'_, Vec<u8>>"), "<a::C as a::T>::run::Gd");
        assert_eq!(type_head("a::W<fn(u8) -> u8>"), "a::W");
        assert_eq!(type_head("<a::C as a::T>::run::Gd"), "<a::C as a::T>::run::Gd");
    }

    #[test]
    fn type_head_does_not_panic_on_an_unbalanced_type() {
        use super::type_head;
        // a `<` met with the depth at 0 (the `>` at the end is the one of `->`) used to underflow the counter
        assert_eq!(type_head("a<b ->"), "a<b ->");
        assert_eq!(type_head("a<b, c ->"), "a<b, c ->");
        assert_eq!(type_head("->"), "->");
        assert_eq!(type_head("<"), "<");
    }

    #[test]
    fn a_type_with_one_impl_and_a_type_with_none() {
        let set: HashSet<String> = NAMES.iter().map(|s| s.to_string()).collect();
        assert_eq!(drop_impl_of(&set, "a::Guard").as_deref(), Some(NAMES[3]));
        assert_eq!(drop_impl_of(&set, "a::Other"), None);
    }
}

// is_std_name says whether an item is of the standard library (its path starts with the crate core, std or alloc).
fn is_std_name(n: &str) -> bool {
    n.starts_with("core::") || n.starts_with("std::") || n.starts_with("alloc::")
}

/// Whether the type is made of types that name themselves: no type parameter, alias or placeholder in it (looked for through the arguments of an
/// ADT and the elements of a tuple, an array, a slice and a reference).
fn is_plain(ty: &Ty) -> bool {
    match ty.kind() {
        TyKind::Param(_) | TyKind::Alias(..) | TyKind::Bound(..) => false,
        TyKind::RigidTy(RigidTy::Adt(_, args)) => args.0.iter().all(|a| match a {
            GenericArgKind::Type(t) => is_plain(t),
            // default-ok: not a syntax kind: a lifetime or a const argument names no type
            _ => true,
        }),
        TyKind::RigidTy(RigidTy::Tuple(tys)) => tys.iter().all(is_plain),
        TyKind::RigidTy(RigidTy::Array(t, _) | RigidTy::Slice(t) | RigidTy::Ref(_, t, _) | RigidTy::RawPtr(t, _)) => is_plain(&t),
        // default-ok: not a syntax kind: a number, a closure, a function: nothing in it to normalize
        _ => true,
    }
}
