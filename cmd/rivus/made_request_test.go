package main

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A value that a call both reads as a sink and puts in the object it makes (NewRequest and the URL of the request) is one
// finding when it goes unchanged to a sink of that field (Client.Do at arg0.URL.Host): the one where the object is made.
// A value that left that place on any way is reported at both (testdata/go-made-request: a case that ends in Q).
func TestMadeRequestSent(t *testing.T) {
	t.Parallel()
	dir := "../../testdata/go-made-request"
	src, err := os.ReadFile(dir + "/main.go")
	if err != nil {
		t.Fatal(err)
	}
	var res struct {
		Findings []struct {
			Source       struct{ Func string }
			Sink         struct{ Symbol string }
			OtherSources []struct{ Func string } `json:"other_sources"`
		}
	}
	out := runIn(t, binary, dir, nil, "analyze", "-no-project-rules", "-rules", "lab.yaml", "-rules", "made.yaml", "./...")
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	// made and sent are the handlers with a finding where the object is made, and where it is sent
	made, sent := map[string]bool{}, map[string]bool{}
	for _, f := range res.Findings {
		into := made
		if s := f.Sink.Symbol; strings.HasSuffix(s, ".Do") || strings.HasSuffix(s, ".RoundTrip") || strings.HasSuffix(s, ".fetch") {
			into = sent
		}
		into[f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]] = true
		for _, o := range f.OtherSources {
			into[o.Func[strings.LastIndex(o.Func, ".")+1:]] = true
		}
	}
	handlers := regexp.MustCompile(`(?m)^func (\w+)\(w http\.ResponseWriter`).FindAllStringSubmatch(string(src), -1)
	if len(handlers) < 19 {
		t.Fatalf("read %d handlers", len(handlers))
	}
	var names []string
	for _, h := range handlers {
		name := h[1]
		names = append(names, name)
		wantMade := name != "onlyWritten"
		wantSent := strings.HasSuffix(name, "Q") || name == "onlyWritten"
		if made[name] != wantMade || sent[name] != wantSent {
			t.Errorf("%s: a finding where made %t, where sent %t; want %t, %t", name, made[name], sent[name], wantMade, wantSent)
		}
	}
	if !slices.Contains(names, "sent") {
		t.Fatal("no case that is sent as it is made")
	}
}
