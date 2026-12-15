// Package keyindex: the elements of a slice that a linear search finds by a key have a cell for each constant key, as the values of a
// map do (internal/taint/keyindex.go). A key that is not a constant, or a function that is not such a search, is any element as before.
package keyindex

import "example.com/cases/lib"

type slot struct{ k, v string }

// Ctx is a bag read by key: the index of a key is found by a loop over the slots, and a missing key is added.
type Ctx struct{ slots []slot }

func (c *Ctx) at(k string) int {
	for i := 0; i < len(c.slots); i++ {
		if c.slots[i].k == k {
			return i
		}
	}
	c.slots = append(c.slots, slot{k: k})
	return len(c.slots) - 1
}

func (c *Ctx) Set(k, v string) {
	i := c.at(k)
	c.slots[i].v = v
}

func (c *Ctx) Get(k string) string {
	i := c.at(k)
	return c.slots[i].v
}

// A write under one constant and a read under another: no flow.
func OtherKey() {
	c := &Ctx{}
	c.Set("tok", lib.Source())
	lib.Sink(c.Get("user")) // @sink(none)
}

// The same constant: a flow.
func SameKey() {
	c := &Ctx{}
	c.Set("tok", lib.Source()) // @source(same)
	lib.Sink(c.Get("tok"))     // @sink(same)
}

// Another key written in between does not hide the first.
func BothKeys() {
	c := &Ctx{}
	c.Set("tok", lib.Source()) // @source(both)
	c.Set("user", "x")
	lib.Sink(c.Get("tok")) // @sink(both)
}

// A key that is not a constant is any element.
func DynamicKey(k string) {
	c := &Ctx{}
	c.Set(k, lib.Source())  // @source(dyn)
	lib.Sink(c.Get("user")) // @sink(dyn)
}

func DynamicRead(k string) {
	c := &Ctx{}
	c.Set("tok", lib.Source()) // @source(dynr)
	lib.Sink(c.Get(k))         // @sink(dynr)
}

// File is a path and its content: a fake file system, an ordered slice of files found by a range.
type File struct {
	Path    string
	Content string
}

type FS struct{ files []File }

func (s *FS) find(path string) int {
	for i, f := range s.files {
		if f.Path == path {
			return i
		}
	}
	return -1
}

func (s *FS) ReadAll(path string) string {
	if i := s.find(path); i >= 0 {
		return s.files[i].Content
	}
	return ""
}

func (s *FS) WriteFile(path, content string) {
	if i := s.find(path); i >= 0 {
		s.files[i].Content = content
		return
	}
	s.files = append(s.files, File{path, content})
}

func (s *FS) Append(path, line string) {
	s.WriteFile(path, s.ReadAll(path)+line+"\n")
}

func FileOtherPath() {
	fs := &FS{}
	fs.WriteFile("a", lib.Source())
	lib.Sink(fs.ReadAll("b")) // @sink(none)
}

func FileSamePath() {
	fs := &FS{}
	fs.WriteFile("a", lib.Source()) // @source(file)
	lib.Sink(fs.ReadAll("a"))       // @sink(file)
}

// A file that was written twice (the second write finds the first).
func FileRewritten() {
	fs := &FS{}
	fs.WriteFile("a", "x")
	fs.WriteFile("b", lib.Source()) // @source(rew)
	fs.WriteFile("a", "y")
	lib.Sink(fs.ReadAll("a")) // @sink(none)
	lib.Sink(fs.ReadAll("b")) // @sink(rew)
}

// Append reads the file it writes: the line goes to the file of its path only.
func FileAppend() {
	fs := &FS{}
	fs.WriteFile("state", "const")
	fs.Append("log", lib.Source()) // @source(app)
	lib.Sink(fs.ReadAll("state"))  // @sink(none)
	lib.Sink(fs.ReadAll("log"))    // @sink(app)
}

// The same through a holder that keeps the file system: the key is given in a function that the holder calls.
type holder struct{ fs *FS }

func (h *holder) record(line string) { h.fs.Append("log", line) }

func run(fs *FS, line string) {
	h := &holder{fs: fs}
	h.record(line)
}

func ThroughHolder() {
	fs := &FS{}
	fs.WriteFile("state", "const")
	run(fs, lib.Source())         // @source(held)
	lib.Sink(fs.ReadAll("state")) // @sink(none)
	lib.Sink(fs.ReadAll("log"))   // @sink(held)
}

// A path that is not a constant is any file.
func FileDynamic(p string) {
	fs := &FS{}
	fs.WriteFile(p, lib.Source()) // @source(fdyn)
	lib.Sink(fs.ReadAll("a"))     // @sink(fdyn)
}

// A function that returns an index but does not find it by a key is not a search: the element is any element.
func (s *FS) first(path string) int {
	if len(s.files) > 0 {
		return 0
	}
	return -1
}

func (s *FS) PutFirst(path, content string) {
	if i := s.first(path); i >= 0 {
		s.files[i].Content = content
	}
}

func (s *FS) GetFirst(path string) string {
	if i := s.first(path); i >= 0 {
		return s.files[i].Content
	}
	return ""
}

func NotASearch() {
	fs := &FS{files: []File{{"a", ""}}}
	fs.PutFirst("a", lib.Source()) // @source(nots)
	lib.Sink(fs.GetFirst("b"))     // @sink(nots)
}

// A search of one object does not name the cell of an element of another object.
type item struct{ id, v string }

type Dir struct{ rs []item }

func (d *Dir) byID(id string) int {
	for i := 0; i < len(d.rs); i++ {
		if d.rs[i].id == id {
			return i
		}
	}
	return -1
}

func OtherSlice() {
	d, e := &Dir{}, &Dir{}
	d.rs = append(d.rs, item{id: "1"})
	e.rs = append(e.rs, item{id: "2", v: lib.Source()}) // @source(other)
	if i := d.byID("1"); i >= 0 {
		lib.Sink(e.rs[i].v) // @sink(other)
	}
}

// An element that is searched by two fields is two keys of one cell: neither is a cell of its own.
type rec struct{ id, name, v string }

type Pair struct{ rs []rec }

func (d *Pair) byName(n string) int {
	for i := 0; i < len(d.rs); i++ {
		if d.rs[i].name == n {
			return i
		}
	}
	return -1
}

func (d *Pair) byID(id string) int {
	for i := 0; i < len(d.rs); i++ {
		if d.rs[i].id == id {
			return i
		}
	}
	return -1
}

func TwoFields() {
	d := &Pair{}
	d.rs = append(d.rs, rec{id: "1", name: "alice"})
	if i := d.byID("1"); i >= 0 {
		d.rs[i].v = lib.Source() // @source(two)
	}
	if j := d.byName("alice"); j >= 0 {
		lib.Sink(d.rs[j].v) // @sink(two)
	}
}

// A key field that is written after the element is made moves the element to another key, so the cells of its keys are not used.
type tagged struct{ tag, v string }

type Tags struct{ ts []tagged }

func (d *Tags) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Tags) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		d.ts[i].tag = to
	}
}

func Renamed() {
	d := &Tags{}
	d.ts = append(d.ts, tagged{tag: "a"})
	if i := d.byTag("a"); i >= 0 {
		d.ts[i].v = lib.Source() // @source(renamed)
	}
	d.rename("a", "b")
	if j := d.byTag("b"); j >= 0 {
		lib.Sink(d.ts[j].v) // @sink(renamed)
	}
}
