package valuecalls

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irspill"
)

// recvBoxCall reads the function again from the source, as a later pass does, and returns its Fn call.
func recvBoxCall(t *testing.T, src ir.Source, holder string) *ir.Callee {
	t.Helper()
	f, _ := ir.Get(src, ir.FuncID(holder))
	if f == nil {
		t.Fatalf("no function %s", holder)
	}
	for _, b := range f.Blocks {
		for i := range b.Instrs {
			if in := &b.Instrs[i]; in.Op == ir.OpCall && isFnCall(in.Callee) {
				return in.Callee
			}
		}
	}
	t.Fatalf("no call through Fn::call in %s", holder)
	return nil
}

// snapshot is the function as a value (a copy of the struct would share its blocks with the one the source gives).
func snapshot(t *testing.T, src ir.Source, id string) []byte {
	t.Helper()
	f, _ := ir.Get(src, ir.FuncID(id))
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func readRecvBoxProgram(t *testing.T) *ir.Program {
	t.Helper()
	fh, err := os.Open(filepath.Join("testdata", "recvbox_generic.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	prog, err := ir.Read(fh)
	if err != nil {
		t.Fatal(err)
	}
	return prog
}

func diskRecvBoxSource(t *testing.T) ir.Source {
	t.Helper()
	d := irspill.FromProgram(irspill.NewIn(t.TempDir(), 0, nil), readRecvBoxProgram(t), irspill.SourceOptions{Cache: -1})
	t.Cleanup(d.Release)
	return d
}

// A call through the Fn of a generic box (`(self.f)()`) has the address of the box as its receiver; the mark has to be
// on the function as the source gives it afterwards, also when the source keeps no function in memory.
func TestRecvBoxStaysOnAGenericBoxCallWithoutACache(t *testing.T) {
	const holder = "lib::zz::run"
	for name, src := range map[string]ir.Source{
		"disk (no cache)": diskRecvBoxSource(t),
		"memory":          ir.MemSource(readRecvBoxProgram(t)),
	} {
		t.Run(name, func(t *testing.T) {
			if recvBoxCall(t, src, holder).RecvBox {
				t.Fatal("RecvBox is set before the resolution")
			}
			// the source gives the function it still has in memory to whoever asks, so let it go: what a pass reads
			// then is a copy that the source does not keep
			runtime.GC()
			Resolve(src)
			c := recvBoxCall(t, src, holder)
			if !c.RecvBox {
				t.Fatalf("RecvBox is lost after the resolution: %+v", c)
			}
			mustKeep(t, c, "lib::zz::mk::{closure#0}", "lib::zz::mk::{closure#1}")
			// a second run changes nothing
			want := snapshot(t, src, holder)
			Resolve(src)
			if !recvBoxCall(t, src, holder).RecvBox {
				t.Error("RecvBox is lost by the second resolution")
			}
			if got := snapshot(t, src, holder); !bytes.Equal(want, got) {
				t.Errorf("the second resolution changed the function:\nbefore %s\nafter  %s", want, got)
			}
		})
	}
}
