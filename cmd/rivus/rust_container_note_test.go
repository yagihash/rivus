package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The flows of testdata/rust-flow/src/container_note.rs have the container_element_imprecision note at the call that turns an
// element told apart ("[k]") into any element: the call of a function that reads "[]" (internal/taint/summary_apply.go) and the
// call that makes a map of the elements of an array (mapMadeOfElements). The fixed-case run only counts flows, so it would not see
// the note go.
func TestRustContainerNoteOnFixedCases(t *testing.T) {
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
	irFile := filepath.Join(t.TempDir(), "ir.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	args := append([]string{"analyze"}, heavyLimits("-sites", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml"), "-numeric-taint")...)
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err = notFailedIf(err, curatedAllowUnconverged); err != nil {
		t.Fatal(err)
	}
	type pos struct {
		File string `json:"file"`
		Line int    `json:"line"`
	}
	var rep struct {
		Findings []struct {
			Sink struct {
				Func     string `json:"func"`
				Position pos    `json:"position"`
			} `json:"sink"`
			Uncertainties []struct {
				Kind     string `json:"kind"`
				Func     string `json:"func"`
				Position pos    `json:"position"`
			} `json:"uncertainties"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	// the function of the sink, and the function whose line has the note
	for _, want := range []struct{ fn, noteFn string }{
		{"rust_flow::container_note::any_element_of_one", "rust_flow::container_note::any_element_of_one"},
		{"rust_flow::container_note::map_from_elements", "rust_flow::container_note::map_from_elements"},
		// a Vec written whole by push and read by an index
		{"rust_flow::container_note::vec_push_read", "rust_flow::container_note::vec_push_read"},
		// the same, read by a model of the library (String::clone of the index call's result)
		{"rust_flow::container_note::vec_push_clone", "rust_flow::container_note::vec_push_clone"},
		// a slot of a Vec written and read by an index inside a search: the field of the element that the index call hands back
		{"rust_flow::container_note::slot_search", "rust_flow::container_note::Store::get"},
		// a write through get_mut by a key that is not a constant lands in the whole map, and a read of a constant key finds it (mapkeyalias.go)
		{"rust_flow::map_keys::alias_unknown_key", "rust_flow::map_keys::alias_unknown_key"},
		// a map made of pairs holds the key and the value in one place (map_from_pairs.rs)
		{"rust_flow::map_from_pairs::btree_from_value", "rust_flow::map_from_pairs::btree_from_value"},
		{"rust_flow::map_from_pairs::btree_from_key_value_read", "rust_flow::map_from_pairs::btree_from_key_value_read"},
		{"rust_flow::map_from_pairs::hash_from_key", "rust_flow::map_from_pairs::hash_from_key"},
		{"rust_flow::map_from_pairs::collect_hash_value", "rust_flow::map_from_pairs::collect_hash_value"},
		{"rust_flow::map_from_pairs::collect_btree_key", "rust_flow::map_from_pairs::collect_btree_key"},
		{"rust_flow::map_from_pairs::from_iter_value", "rust_flow::map_from_pairs::from_iter_value"},
	} {
		found, noted := false, false
		for _, f := range rep.Findings {
			if f.Sink.Func != want.fn || !strings.HasSuffix(f.Sink.Position.File, ".rs") {
				continue
			}
			found = true
			for _, u := range f.Uncertainties {
				if u.Kind == "container_element_imprecision" && u.Func == want.noteFn {
					noted = true
				}
			}
		}
		if !found {
			t.Errorf("no finding at the sink of %s", want.fn)
		} else if !noted {
			t.Errorf("the finding at the sink of %s has no container_element_imprecision note in the function of the call", want.fn)
		}
	}
	// a write to the cell of the key that get_mut named, and the write of values_mut to every value, reach a read of a constant key as
	// what they are: no note (mapaliascells.go). slot_const is not a map: it is the field of an element of a Vec written and read by a
	// constant index (xs[0].v): a field of an element read by a constant index is not the index call, so no note (indexModelCall in
	// state_notes.go; a read of xs[0] itself, with no field, still has the note)
	for _, fn := range []string{"alias_same_index", "alias_same_get", "alias_values_mut", "alias_moved", "alias_iter_mut", "from_map_identity_same", "slot_const"} {
		found := false
		for _, f := range rep.Findings {
			if f.Sink.Func != "rust_flow::map_keys::"+fn && f.Sink.Func != "rust_flow::map_from_pairs::"+fn && f.Sink.Func != "rust_flow::container_note::"+fn {
				continue
			}
			found = true
			for _, u := range f.Uncertainties {
				if u.Kind == "container_element_imprecision" {
					t.Errorf("the finding at the sink of %s has a container_element_imprecision note", fn)
				}
			}
		}
		if !found {
			t.Errorf("no finding at the sink of %s", fn)
		}
	}
}
