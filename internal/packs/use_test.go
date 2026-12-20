package packs

import (
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

func fn(id string, dep bool, params []ir.Param, calls ...ir.Callee) *ir.Func {
	f := &ir.Func{ID: ir.FuncID(id), Dep: dep, Params: params, Blocks: []ir.Block{{}}}
	for i := range calls {
		c := calls[i]
		f.Blocks[0].Instrs = append(f.Blocks[0].Instrs, ir.Instr{Op: ir.OpCall, Callee: &c})
	}
	return f
}

func TestUsedUnitsGo(t *testing.T) {
	prog := &ir.Program{
		Funcs: []*ir.Func{
			// the project calls a framework, and a function of a library that has no body in the program
			fn("example.com/app.Handler", false, []ir.Param{{Type: "*github.com/gin-gonic/gin.Context"}},
				ir.Callee{Kind: ir.CalleeStatic, Func: "github.com/gin-gonic/gin.New", Symbol: "github.com/gin-gonic/gin.New"},
				ir.Callee{Kind: ir.CalleeStatic, Func: "example.com/app/internal.Helper"}),
			// the framework's body is read, and it calls a library
			fn("github.com/gin-gonic/gin.New", true, nil,
				ir.Callee{Kind: ir.CalleeStatic, Func: "github.com/jmoiron/sqlx.Open"}),
			// a driver that is only imported: its init is in the program
			fn("github.com/lib/pq.init", true, nil),
			// the project's own packages are not libraries
			fn("example.com/app/internal.Helper", false, []ir.Param{{Type: "map[string]*github.com/google/go-github/v66/github.Issue"}}),
		},
	}
	got := UsedUnits(ir.MemSource(prog))
	var names []string
	for _, u := range got {
		names = append(names, u.Name)
	}
	want := []string{
		"github.com/gin-gonic/gin",
		"github.com/google/go-github/v66/github",
		"github.com/jmoiron/sqlx",
		"github.com/lib/pq",
	}
	// (a name that is no package of a library, like `map`, is a unit as well: the build tells which are libraries)
	have := map[string]bool{}
	for _, n := range names {
		have[n] = true
	}
	for _, n := range want {
		if !have[n] {
			t.Errorf("%s is not among the used units: %v", n, names)
		}
	}
}

func TestUsedUnitsDartAndRust(t *testing.T) {
	prog := &ir.Program{
		Funcs: []*ir.Func{
			fn("file:lib/main.dart#main", false, []ir.Param{{Type: "package:shelf/src/request.dart#Request"}},
				ir.Callee{Kind: ir.CalleeStatic, Func: "package:dart_frog/dart_frog.dart#Route.run"}),
			fn("package:app/src/x.dart#X.go", false, nil),
			// a package that the project holds in its directory (a path dependency) is not marked as a dependency's
			fn("package:dart_frog/dart_frog.dart#Route.run", false, nil,
				ir.Callee{Kind: ir.CalleeStatic, Symbol: "package:sqlite3/sqlite3.dart#Database.execute"}),
			fn("web::handler", false, []ir.Param{{Type: "&axum::extract::Query<hyper::Body>"}},
				ir.Callee{Kind: ir.CalleeStatic, Func: "<tera::Tera as core::default::Default>::default"}),
		},
	}
	got := UsedUnits(ir.MemSource(prog))
	have := map[Unit]bool{}
	for _, u := range got {
		have[u] = true
	}
	for _, u := range []Unit{{"dart", "shelf"}, {"dart", "dart_frog"}, {"dart", "sqlite3"}, {"rust", "axum"}, {"rust", "hyper"}, {"rust", "tera"}} {
		if !have[u] {
			t.Errorf("%v is not among the used units: %v", u, got)
		}
	}
	for _, u := range []Unit{{"dart", "app"}, {"rust", "web"}} {
		if have[u] {
			t.Errorf("%v is the project's own: %v", u, got)
		}
	}
}

func TestForTypeNames(t *testing.T) {
	var got []string
	forTypeNames("func(*a/b.T, map[string][]c.D) (e::F<g::H>, package:p/p.dart#Q?)", func(n string) { got = append(got, n) })
	want := []string{"func", "a/b.T", "map", "string", "c.D", "e::F", "g::H", "package:p/p.dart#Q"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

// A use says whether the project's own code makes it, and one caller: the project's when there is one.
func TestUsesSaysFromWhere(t *testing.T) {
	prog := &ir.Program{
		Funcs: []*ir.Func{
			fn("example.com/app.Handler", false, nil, ir.Callee{Kind: ir.CalleeStatic, Func: "github.com/gin-gonic/gin.New"}),
			// only a dependency's body calls sqlx; gin is called by it too, and the project's caller stays the example
			fn("github.com/gin-gonic/gin.New", true, nil,
				ir.Callee{Kind: ir.CalleeStatic, Func: "github.com/jmoiron/sqlx.Open"},
				ir.Callee{Kind: ir.CalleeStatic, Func: "github.com/gin-gonic/gin/render.HTML"}),
		},
	}
	got := map[string]UnitUse{}
	for _, u := range Uses(ir.MemSource(prog)) {
		got[u.Name] = u
	}
	if u := got["github.com/gin-gonic/gin"]; !u.FromProject || u.Caller != "example.com/app" {
		t.Errorf("gin: %+v", u)
	}
	if u := got["github.com/jmoiron/sqlx"]; u.FromProject || u.Caller != "github.com/gin-gonic/gin" {
		t.Errorf("sqlx: %+v", u)
	}
}
