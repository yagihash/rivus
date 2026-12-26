package main

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// notTraits are what the rows of the bundled Rust files without self_first are functions of: types and modules. A call
// of such a function gives self among the arguments in both forms (the content of arg0 is apart: cannotSayOfSelf). A call
// through a trait gives self as the receiver, so a model file would read more into the positions of a row on a method of a
// trait than the rule file says.
var notTraits = []string{
	"http::HeaderMap", "http::HeaderValue", "http::Uri", "http::request::Request",
	"url::Url", "serde_urlencoded", "urlencoding",
	"serde_json", "serde_json::Map",
	"std::env",
	"actix_web::HttpRequest", "actix_web::dev::ConnectionInfo", "actix_web::http::header::HeaderMap",
	"actix_web::http::header::HeaderValue", "actix_web::web::Form", "actix_web::web::Json", "actix_web::web::Path",
	"actix_web::web::Query",
	"tonic::Request", "tonic::request::Request", "tonic::Response", "tonic::response::Response", "tonic::Streaming",
	"tonic::codec::decode::Streaming", "tonic::metadata::MetadataMap", "tonic::metadata::map::MetadataMap",
	"tonic::metadata::MetadataValue", "tonic::metadata::value::MetadataValue",
}

// rowsNotTraits are the modules and types (no traits) whose sinks are in rule files that do not say self_first.
var rowsNotTraits = []string{"tokio::fs", "tokio::fs::File", "axum::response::Redirect"}

// checkRowSelfFirst compares, row by row, the mark of the rows that have positions (sinks, checks, sources that name
// an argument) as checkSelfFirst does for the functions, with rowsNotTraits, and takes the mark out of every row.
func checkRowSelfFirst(t *testing.T, want, got map[string]any) {
	t.Helper()
	marks := func(section any, out map[string]bool) {
		var walk func(v any)
		walk = func(v any) {
			switch v := v.(type) {
			case []any:
				for _, x := range v {
					walk(x)
				}
			case map[string]any:
				if self, ok := v["SelfFirst"].(bool); ok {
					symbol, _ := v["Symbol"].(string)
					positions := v["Kind"] == nil || v["Out"] != nil || v["Params"] != nil || v["Operand"] != nil || v["Recv"] == true
					if positions && self {
						out[symbol] = true
					}
					delete(v, "SelfFirst")
					return
				}
				for _, x := range v {
					walk(x)
				}
			}
		}
		walk(section)
	}
	unused := slices.Clone(rowsNotTraits)
	for k := range want {
		if k == "SelfFirst" {
			continue
		}
		w, g := map[string]bool{}, map[string]bool{}
		marks(want[k], w)
		marks(got[k], g)
		for symbol := range w {
			if !g[symbol] {
				t.Errorf("%s: %s: self_first of the row is lost", k, symbol)
			}
		}
		for symbol := range g {
			if w[symbol] {
				continue
			}
			owner := symbol[:max(0, strings.LastIndex(symbol, "::"))]
			if !slices.Contains(rowsNotTraits, owner) {
				t.Errorf("%s: %s: a model file counts self as arg0 and its rule file does not, and it may be the method of a trait", k, symbol)
			}
			unused = slices.DeleteFunc(unused, func(o string) bool { return o == owner })
		}
	}
	if len(unused) > 0 {
		t.Errorf("rowsNotTraits that no row needs: %v", unused)
	}
}

// checkSelfFirst compares which functions count self as arg0, and takes that out of want and got. A model file of Rust
// says so of every function; the files that do not say self_first may differ only on the functions of notTraits.
func checkSelfFirst(t *testing.T, want, got map[string]any) {
	t.Helper()
	w, g := want["SelfFirst"].(map[string]any), got["SelfFirst"].(map[string]any)
	delete(want, "SelfFirst")
	delete(got, "SelfFirst")
	for symbol := range w {
		if g[symbol] == nil {
			t.Errorf("%s: self_first is lost", symbol)
		}
	}
	unused := slices.Clone(notTraits)
	for symbol := range g {
		if w[symbol] != nil {
			continue
		}
		owner := symbol[:max(0, strings.LastIndex(symbol, "::"))]
		if !slices.Contains(notTraits, owner) {
			t.Errorf("%s: a model file counts self as arg0 and its rule file does not, and it may be the method of a trait", symbol)
		}
		unused = slices.DeleteFunc(unused, func(o string) bool { return o == owner })
	}
	if len(unused) > 0 {
		t.Errorf("notTraits that no row needs: %v", unused)
	}
}

// madeRust is a rule file of Rust with the rows.
func madeRust(selfFirst bool, rows ...model.Propagator) *model.RuleSet {
	rs := madeSet("rust", rows...)
	rs.SelfFirst = selfFirst
	return rs
}

func moves(symbol, from, to string) model.Propagator {
	return model.Propagator{Symbol: symbol, Flows: []model.Flow{{From: from, To: to}}}
}

// The positions of a row are written as they are, with self_first and without, on a method and on a function that has
// no receiver.
func TestConvertedRustPositionsAreKept(t *testing.T) {
	rows := []model.Propagator{
		moves("a::T::first", "arg0", "result"),
		moves("a::T::last", "arg2", "arg0"),
		moves("a::T::every", "args", "result"),
		moves("a::T::new", "arg0", "result"), // no receiver
		{Symbol: "a::T::none", Pure: true},
	}
	for name, selfFirst := range map[string]bool{"self_first": true, "without": false} {
		t.Run(name, func(t *testing.T) {
			all, read := convertAndRead(t, []*model.RuleSet{madeRust(selfFirst, rows...)})
			if len(all[0].left) > 0 {
				t.Fatalf("not converted: %v", all[0].left)
			}
			if all[0].done.SelfFirst != selfFirst {
				t.Errorf("self_first of what is converted: %v", all[0].done.SelfFirst)
			}
			// a model file of Rust counts self as arg0 whatever the rule file said
			if !read[0].SelfFirst {
				t.Error("what is read does not count self as arg0")
			}
			got := map[string][]model.Flow{}
			for _, p := range read[0].Propagators {
				got[p.Symbol] = p.Flows
			}
			for _, p := range rows {
				if !reflect.DeepEqual(got[p.Symbol], p.Flows) {
					t.Errorf("%s: flows %+v, want %+v", p.Symbol, got[p.Symbol], p.Flows)
				}
			}
		})
	}
}

// A row of Rust that names recv in its moves is left out and counted once, with whatever else it says.
func TestRustRecvIsNotConverted(t *testing.T) {
	call := func(c model.CallRow) model.Propagator {
		return model.Propagator{Symbol: "a::T::call", Flows: []model.Flow{{From: "arg1", To: "result"}}, Calls: []model.CallRow{c}}
	}
	both := moves("a::T::both", "recv", "recv")
	both.NumericFlows = []model.Flow{{From: "recv", To: "result"}}
	beside := moves("a::T::beside", "recv", "result")
	beside.Reorders, beside.SharedFields = true, []int{0}
	other := moves("a::T::other", "recv", "result")
	other.Boundary = "nowhere"
	for name, c := range map[string]struct {
		row  model.Propagator
		want counts
	}{
		"from":                   {moves("a::T::from", "recv", "result"), counts{"recv": 1}},
		"to the content":         {moves("a::T::to", "arg1", "recv.content"), counts{"recv": 1}},
		"a numeric move":         {model.Propagator{Symbol: "a::T::len", Pure: true, NumericFlows: []model.Flow{{From: "recv", To: "result"}}}, counts{"recv": 1}},
		"the called function":    {call(model.CallRow{Fn: "recv"}), counts{"recv": 1}},
		"what it is called with": {call(model.CallRow{Fn: "arg1", With: model.WithList{"recv"}}), counts{"recv": 1}},
		"what it returns":        {call(model.CallRow{Fn: "arg1", Ret: "recv"}), counts{"recv": 1}},
		"what it writes":         {call(model.CallRow{Fn: "arg1", Writes: map[int]string{0: "recv"}}), counts{"recv": 1, "calls with writes": 1}},
		"several places":         {both, counts{"recv": 1}},
		"with keys that convert": {beside, counts{"recv": 1}},
		"with another key":       {other, counts{"recv": 1, "boundary nowhere": 1}},
	} {
		for _, selfFirst := range []bool{true, false} {
			rs := madeRust(selfFirst, c.row, moves("a::T::kept", "arg0", "result"))
			got, err := convert(rs)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.left, c.want) {
				t.Errorf("%s, self_first %v: not converted %v, want %v", name, selfFirst, got.left, c.want)
			}
			if len(got.done.Propagators) != 1 || got.done.Propagators[0].Symbol != "a::T::kept" {
				t.Errorf("%s, self_first %v: converted %+v", name, selfFirst, got.done.Propagators)
			}
		}
	}
	// in Go the receiver is recv in both forms
	got, err := convert(madeSet("go", moves("(a.T).From", "recv", "result")))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.left) > 0 {
		t.Errorf("go: not converted %v", got.left)
	}
}

// A row of Rust that writes the content of arg0 means less with self_first, so without it the row is left out.
func TestRustContentOfArg0NeedsSelfFirst(t *testing.T) {
	write := moves("a::T::write", "arg1", "arg0.content")
	numeric := model.Propagator{Symbol: "a::T::len", Pure: true, NumericFlows: []model.Flow{{From: "arg1", To: "arg0.content"}}}
	other := moves("a::T::other", "arg0", "arg1.content")
	both := moves("a::T::both", "arg1", "arg0.content")
	both.Flows = append(both.Flows, model.Flow{From: "recv", To: "result"})
	for name, c := range map[string]struct {
		rs   *model.RuleSet
		want counts
		kept int
	}{
		"without self_first":        {madeRust(false, write), counts{"arg0.content without self_first": 1}, 0},
		"a numeric move":            {madeRust(false, numeric), counts{"arg0.content without self_first": 1}, 0},
		"with self_first":           {madeRust(true, write), counts{}, 1},
		"the content of another":    {madeRust(false, other), counts{}, 1},
		"beside recv":               {madeRust(false, both), counts{"recv": 1, "arg0.content without self_first": 1}, 0},
		"in go, where recv is self": {madeSet("go", moves("a.Write", "arg1", "arg0.content")), counts{}, 1},
	} {
		got, err := convert(c.rs)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.left, c.want) || len(got.done.Propagators) != c.kept {
			t.Errorf("%s: not converted %v, want %v; converted %d rows, want %d", name, got.left, c.want, len(got.done.Propagators), c.kept)
		}
	}
}

// A model file says self_first by its language, so a file of another language cannot say it.
func TestSelfFirstOfAnotherLanguageIsNotConverted(t *testing.T) {
	rs := madeSet("go", moves("a.F", "arg0", "result"))
	rs.SelfFirst = true
	got, err := convert(rs)
	if err != nil {
		t.Fatal(err)
	}
	if want := (counts{"self_first": 1}); !reflect.DeepEqual(got.left, want) {
		t.Errorf("not converted %v, want %v", got.left, want)
	}
	if got.done.SelfFirst {
		t.Error("self_first is converted")
	}
}

// The comparisons through a trait count self as arg0 in the rule file, and are read so.
func TestConvertedComparisonsCountSelf(t *testing.T) {
	embedded, all, read := readBack(t)
	i := slices.IndexFunc(embedded, func(rs *model.RuleSet) bool { return rs.Origin == "builtin:rust-pure.yaml" })
	if i < 0 {
		t.Fatal("no rust-pure.yaml")
	}
	if !all[i].done.SelfFirst || !read[i].SelfFirst {
		t.Errorf("self_first: converted %v, read %v", all[i].done.SelfFirst, read[i].SelfFirst)
	}
	for _, symbol := range []string{
		"std::cmp::PartialEq::eq", "std::cmp::PartialEq::ne", "std::cmp::PartialOrd::partial_cmp", "std::cmp::PartialOrd::lt",
		"std::cmp::PartialOrd::le", "std::cmp::PartialOrd::gt", "std::cmp::PartialOrd::ge", "std::cmp::Ord::cmp",
	} {
		var got []model.Flow
		for _, p := range read[i].Propagators {
			if p.Symbol == symbol {
				got = append(got, p.Flows...)
			}
		}
		if want := []model.Flow{{From: "args", To: "result"}}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: flows %+v, want %+v", symbol, got, want)
		}
	}
}
