// Package mapkv: the key and the value of a map are told apart. What is written to a key is read by what reads the keys
// (the key of a range) and not by what reads the values (m[k], the value of a range), and the other way round
// (internal/taint/transfer.go: the key is the cell "[k]", the value "[]").
//
// The shape is the one of memos' core/memoexport/reader.go, made small: the names of the entries of a zip archive
// (archive/zip.FileHeader.Name, a field source of the built-in rules) are the keys of a map, and what is put in a path is
// read from the contents of an entry.
package mapkv

import (
	"archive/zip"
	"encoding/json"
	"io"
	"maps"

	"example.com/cases/lib"
)

type record struct {
	Filename string `json:"filename"`
}

// --- the key and the value apart: the value is made here, not taken from the archive ---

type index struct {
	entries map[string]*record
}

func newIndex(zr *zip.Reader) *index {
	ix := &index{entries: map[string]*record{}}
	for _, file := range zr.File {
		ix.entries[file.Name] = &record{Filename: "fixed"} // @source(key)
	}
	return ix
}

func (ix *index) get(name string) *record { return ix.entries[name] }

// The value read by its key carries nothing of the key.
func IndexValue(zr *zip.Reader) {
	ix := newIndex(zr)
	lib.Sink(ix.get("manifest.json").Filename) // @sink(none)
}

// The key of a range is the key that was written: a flow.
func IndexRangeKey(zr *zip.Reader) {
	ix := newIndex(zr)
	for k := range ix.entries {
		lib.Sink(k) // @sink(key)
	}
}

// The value of a range is a value: no flow.
func IndexRangeValue(zr *zip.Reader) {
	ix := newIndex(zr)
	for _, v := range ix.entries {
		lib.Sink(v.Filename) // @sink(none)
	}
}

// The key put in a path itself: a flow.
func KeyAsPath(zr *zip.Reader) {
	for _, file := range zr.File {
		m := map[string]bool{}
		m[file.Name] = true // @source(keypath)
		for k := range m {
			lib.Sink(k) // @sink(keypath)
		}
	}
}

// --- memos: the value is the *zip.File the name was read from ---

type archive struct {
	entries map[string]*zip.File
}

func openArchive(zr *zip.Reader) *archive {
	a := &archive{entries: map[string]*zip.File{}}
	for _, file := range zr.File {
		a.entries[file.Name] = file // @source(cut)
	}
	return a
}

func (a *archive) read(name string) (*record, error) {
	f, ok := a.entries[name]
	if !ok {
		return nil, io.EOF
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	var r record
	if err := json.NewDecoder(rc).Decode(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

// A false positive that is not made by the map. Reading file.Name puts the label in the cell of the field, in the object
// that the element of zr.File points to (/File/*/[]/*/Name, five steps). The depth limit (K=3) cuts it to /File/*/[]: the
// label then stands for the whole *zip.File, which is the value put in the map, and what (*zip.File).Open gives is
// taken to carry it (access_path_truncated on the path). The name of the entry does not reach the record in truth.
// Kept as it is (G18 D): not writing the cut cell would lose, without a word, the flow of a container whose field was
// read deep down and that is then given whole to a sink (scripts/bench/element-notes.md, "G18 D").
func ArchiveValue(zr *zip.Reader) {
	a := openArchive(zr)
	r, err := a.read("manifest.json")
	if err != nil {
		return
	}
	lib.Sink(r.Filename) // @sink(cut)
}

// --- maps.Keys and maps.Values: iterators over the key and the value of a map ---
//
// The iterator is a function of the standard library with no body: it calls the body of the range as `yield` in code that
// is not read, and there is no model row that could say what it gives (a flow from the map to the result does not reach
// the yield: with such a row the call has no note and the miss is silent). So the flows below are not found, and the call
// of the iterator has an unmodeled_library_call note (TestMapsIteratorsAreNoted); the sinks are marked none for that.

func MapsKeys(zr *zip.Reader) {
	for _, file := range zr.File {
		m := map[string]bool{}
		m[file.Name] = true // @source(mapskeys)
		for k := range maps.Keys(m) {
			lib.Sink(k) // @sink(none): missed, with a note on maps.Keys
		}
	}
}

func MapsValues(zr *zip.Reader) {
	for _, file := range zr.File {
		m := map[string]string{}
		m["k"] = file.Name // @source(mapsvalues)
		for v := range maps.Values(m) {
			lib.Sink(v) // @sink(none): missed, with a note on maps.Values
		}
	}
}
