package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// testdata/rust-flow holds, a module for each syntax of Rust whose flow of values the extractor has to write out (`?`, `+=`, a slice of an array, a thread, `&&` and `||`, ...), the flows and the
// controls with annotations, and the run with -numeric-taint (the values are numbers) must find exactly what they say.
func TestRustFlowSyntaxes(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust-flow"))
	if err != nil {
		t.Fatal(err)
	}
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	c := checkCuratedIROpts(t, dir, stream, ".rs", annotOpts{extraArgs: []string{"-numeric-taint"}})
	if c.detect != 194 || c.quiet != 119 || c.missSilent != 0 || c.missTrace != 1 || c.fp != 10 {
		t.Errorf("want 194 flows to find (the five of match_const.rs: the arm of a `match` on a string literal that runs, the default arm, a scrutinee that is a parameter, and the name that a caller gives to a function that matches on it, a literal (the function is analysed with it) and one that is not, the one of ptr_chain.rs: a write and a read through a chain of two fields of values that ends at a Box, the three of refcell_elem.rs: a write through `borrow_mut` of an `Rc<RefCell<_>>` that a Vec holds, taken out by `iter` or a loop over `&v`, and of a `RefCell` that a HashMap holds, taken out by `values`, read by the index, the eleven of held_ref.rs and elem_field.rs: a write through a `&mut` that a Vec, an array or a Box holds, taken out again by `[]`, `pop`, `into_iter`, `iter_mut` or a loop, or the whole value written through it (`*r = ..`), or a container held in a struct's field, read at the variable the reference was taken from, the twelve of map_from_pairs.rs (one of them a `HashMap::from(m)` of a map, the identity conversion): a map made of pairs (`HashMap::from([(k, v)])`, `HashMap::from_iter`, `BTreeMap::from`, `.collect()`), read by its keys or its values, from the key or the value, with the note, the four of map_pairs_keys.rs: the value of a pair of an array literal whose key is a constant, read by that key (`BTreeMap::from`, `HashMap::from`, `.collect()`), the twenty of map_keys.rs: the value of a map under a constant key, read by the same key, after a write through get_mut (and the one through get_mut of a get_mut, a map in a map, and the two of a write through get_mut that a read of the same key finds, by an index and by get, the one by a key that is not a constant, with the note, the one through values_mut, the one after the map is moved, and the one through iter_mut with a closure), after `retain`, by a clone, by `remove`, by `values`, by a key that is not a constant, in a HashMap and a BTreeMap, the four of model_cell_move.rs: what a model writes into a cell of a container through `&mut`, read after the container is moved or assigned, the nine of deref_field.rs: what a `Deref` of the project's own or a method that returns `&self.0` hands back, read and written, in a callee and in a Drop, the six of fn_iter.rs: a function in a list that a loop over it takes out, in a list of pairs, given to a function that calls it, wrapped by middleware, and in a list that `on` and `add` both fill, the three of fn_captured.rs: a function that a closure captured and calls, the eight of fn_field.rs and fn_vec.rs: a function in a field or in a list of a struct, the three of drop_scrutinee.rs (a guard that a function returns, found through the alias that the summary of the function says), the two of event_bus.rs, the six of container_note.rs, the five of fn_value.rs, the seven of elem_const.rs, the three of derive_clone.rs, the two of thread.rs whose callee is not known, the two of its scope cases, a union and an asm in unmodeled.rs, the six of mutex.rs, the four of overwritten_string.rs, the three of method_overwrite.rs, the one of ref_mut.rs and the three of ref_mut_variants.rs, among them, and the twelve of lock_shape.rs: a field written through a guard of `borrow_mut`, `lock`, `write`, `try_lock`, `try_read`, `try_write` or `lock().expect` and read back by the same field, and the field of the payload that `unwrap` or `expect` of a Result or an Option opens, `Option::expect` too: its model has no `keep_shape` yet, and the payload still reaches the field), no silent miss, one miss with an unsupported_construct trace (a struct in a union field in unmodeled.rs), 119 sinks to keep quiet (the four of map_pairs_keys.rs: the other key of such a map, and the keys of a map whose pair has a constant key and a value that is a source (map_from_pairs.rs), the four of match_const.rs: the arm of the other name, and the default arm that no name reaches, each of them also through a function that is given the name, the one of ptr_chain.rs: the other field of the struct (`s.repo.n`), the two of lock_shape.rs: the other field of what `unwrap` opens, of a Result and of an Option, the six of lock_shape.rs: the other field of what a guard of `borrow_mut`, `lock`, `write`, `try_lock`, `try_read`, `try_write` or `lock().expect` guards, the two of refcell_elem.rs: another Vec, and the keys of a map that `values` does not hand out, the two of map_from_pairs.rs: a map collected from clean pairs, and the other key of the map that `HashMap::from(m)` converts, the four of held_ref.rs: a `&mut` of another variable in a Vec, and the other field of a struct that holds a container of references, the eleven of map_keys.rs: another key than the one written (also after a write through get_mut, and in a map in a map, the outer key and the inner one), the two of model_cell_move.rs, the nine of deref_field.rs: the other field of what a `Deref` or a method that returns `&self.0` hands back, and of the plain struct, the five of fn_iter.rs, the two of fn_captured.rs, the three of fn_field.rs and fn_vec.rs, the three of drop_scrutinee.rs, the two of event_bus.rs, the five of fn_value.rs, the six of elem_const.rs, three of them in derive_clone.rs, the one of rec_path.rs) and ten sinks that are reported wrongly (the one of ptr_chain.rs: the other field of the target of a Box; the one of fn_value.rs: a field written twice, whose callees are the union of what was written; the eight of event_bus.rs: the field that does not hold the value through Vec::push, vec![], Box::new and a channel, and the sink of a subscriber that a topic (three shapes) or the object of a dyn call does not reach), got %+v", c)
	}
}
