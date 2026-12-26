package main

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// sourceAtoms is what the sources of the sets say, one label at one place each, so that rows that a model file joins or
// parts compare equal. The labels of a field are those that model.FieldSources gives it.
func sourceAtoms(t *testing.T, sets []*model.RuleSet) map[string]any {
	t.Helper()
	out := map[string]any{}
	add := func(selfFirst bool, s model.Source) {
		data, err := json.Marshal([]any{selfFirst, s})
		if err != nil {
			t.Fatal(err)
		}
		// SymbolPattern has no exported field
		out[s.SiblingsFunc.String()+" "+string(data)] = true
	}
	fields := map[string][]model.Source{}
	for _, rs := range sets {
		for _, s := range rs.Sources {
			s.Provenance = model.Provenance{}
			if s.Kind == model.KindField {
				fields[s.Field] = append(fields[s.Field], s)
				continue
			}
			s.BySpecificity = false
			// only a callback_param counts its operand by self_first
			selfFirst := rs.SelfFirst && s.Kind == model.KindCallbackParam
			places := []model.Source{s}
			switch {
			case len(s.Out) > 0:
				places = nil
				for _, i := range s.Out {
					one := s
					one.Out = []int{i}
					places = append(places, one)
				}
			case len(s.Params) > 0 || s.Recv:
				places = nil
				for _, i := range s.Params {
					one := s
					one.Params, one.Recv = []int{i}, false
					places = append(places, one)
				}
				if s.Recv {
					one := s
					one.Params = nil
					places = append(places, one)
				}
			case s.To != nil:
				places = nil
				from := 0
				if s.From != nil {
					from = *s.From
				}
				for i := from; i <= *s.To; i++ {
					one := s
					one.From, one.To = &i, &i
					places = append(places, one)
				}
			case s.From != nil && *s.From == 0:
				places[0].From = nil
			}
			for _, p := range places {
				for _, l := range s.Labels {
					p.Labels = []string{l}
					add(selfFirst, p)
				}
			}
		}
	}
	for _, field := range slices.Sorted(maps.Keys(fields)) {
		for _, s := range model.FieldSources(fields, field) {
			for _, l := range s.Labels {
				add(false, model.Source{Kind: model.KindField, Field: field, Labels: []string{l}})
			}
		}
	}
	return out
}

// sameSources converts the set, fails on anything left out, and compares what the sources mean before and after.
func sameSources(t *testing.T, rs *model.RuleSet) *converted {
	t.Helper()
	all, read := convertAndRead(t, []*model.RuleSet{rs})
	if len(all[0].left) > 0 {
		t.Errorf("not converted: %v", all[0].left)
	}
	want, got := sourceAtoms(t, []*model.RuleSet{rs}), sourceAtoms(t, read)
	if !reflect.DeepEqual(want, got) {
		t.Errorf("sources:\nwant %v\n got %v", slices.Sorted(maps.Keys(want)), slices.Sorted(maps.Keys(got)))
	}
	for _, e := range provenanceDiffs([]*model.RuleSet{all[0].done}, read) {
		t.Error(e)
	}
	return all[0]
}

func sourceSet(language string, sources ...model.Source) *model.RuleSet {
	return &model.RuleSet{Name: "rivus/" + language + "/made@1", Origin: "builtin:" + language + "-made.yaml", Sources: sources}
}

var (
	user = []string{"user_input"}
	both = []string{"user_input", "file_content"}
)

func num(i int) *int { return &i }

func TestConvertSourceShapes(t *testing.T) {
	const (
		dartType = "package:a/a.dart#Context"
		call     = "google.golang.org/grpc.NewServer"
	)
	field := func(name string, labels []string) model.Source {
		return model.Source{Kind: model.KindField, Field: name, Labels: labels}
	}
	callback := func(symbol string, from, to *int) model.Source {
		return model.Source{Kind: model.KindCallbackParam, Symbol: symbol, Operand: num(1), From: from, To: to, Labels: both}
	}
	result := func(symbol string, out ...int) model.Source {
		return model.Source{Kind: model.KindCallResult, Symbol: symbol, Out: out, Labels: user}
	}
	param := func(symbol string, recv bool, params ...int) model.Source {
		return model.Source{Kind: model.KindParam, Symbol: symbol, Recv: recv, Params: params, Labels: both}
	}
	paramType := func(typ string, siblings bool, pattern string) model.Source {
		s := model.Source{Kind: model.KindParamType, Type: typ, Siblings: siblings, Labels: user}
		if pattern != "" {
			s.SiblingsFunc = model.NewSymbolPattern(pattern)
		}
		return s
	}
	for _, tc := range []struct {
		name string
		rs   *model.RuleSet
	}{
		{"a field of two labels", sourceSet("go", field("a.T.F", both))},
		{"every field and one", sourceSet("go", field("a.T.*", user), field("a.T.F", []string{"file_content"}))},
		{"one field and every", sourceSet("go", field("a.T.F", user), field("a.T.*", []string{"file_content"}))},
		{"a field in two rows", sourceSet("go", field("a.T.F", user), field("a.T.F", both))},
		{"a range", sourceSet("go", callback("a.Each", num(1), num(2)))},
		{"a range to an argument", sourceSet("go", callback("a.Each", nil, num(1)))},
		{"a range from the first", sourceSet("go", callback("a.Each", num(0), nil))},
		{"every argument", sourceSet("go", callback("a.Each", nil, nil))},
		{"an open range after the first", sourceSet("go", callback("a.Each", num(1), nil))},
		{"an open range beside its first argument", sourceSet("go", callback("a.Each", nil, num(0)), callback("a.Each", num(1), nil))},
		{"parameters and the receiver", sourceSet("go", param("(a.T).M", true, 0, 2))},
		{"the receiver", sourceSet("go", param("(a.T).M", true))},
		{"out", sourceSet("go", result("a.Read", 0, 1))},
		{"out and parameters", sourceSet("go", result("a.Read", 1), param("a.Read", false, 0))},
		{"result and parameters", sourceSet("go", result("a.Read"), param("a.Read", false, 0))},
		{"siblings", sourceSet("dart", paramType(dartType, true, ""))},
		{"siblings_func", sourceSet("dart", paramType(dartType, true, "*/routes/*#onRequest"))},
		{"a marker", sourceSet("go", model.Source{Kind: model.KindParam, Marker: "mustEmbed*", MarkerCall: call, Match: model.MatchImplementations, Labels: both})},
		{"subtypes beside a parameter type", sourceSet("dart", paramType(dartType, false, ""), model.Source{Kind: model.KindParam, Extends: dartType,
			WithParamType: "package:a/a.dart#Call", ExcludeMethods: []string{"*_Pre"}, MarkerCall: "package:a/a.dart#Server.create", Labels: user})},
	} {
		t.Run(tc.name, func(t *testing.T) { sameSources(t, tc.rs) })
	}
}

// A function that has sources and flows has one entry, which says both.
func TestConvertSourceBesideFlows(t *testing.T) {
	rs := sourceSet("go", model.Source{Kind: model.KindParam, Symbol: "a.F", Params: []int{0}, Labels: user},
		model.Source{Kind: model.KindCallbackParam, Symbol: "a.F", Operand: num(1), To: num(1), Labels: user})
	rs.Propagators = []model.Propagator{{Symbol: "a.F", Flows: []model.Flow{{From: "arg0", To: "result"}}}}
	if c := sameSources(t, rs); len(c.done.Propagators) != 1 {
		t.Errorf("flows converted: %v", c.done.Propagators)
	}
}

// A row that a model file cannot say is counted and left out.
func TestConvertSourceThatCannotBeSaid(t *testing.T) {
	param := model.Source{Kind: model.KindParam, Symbol: "a::F", Params: []int{0}, Labels: user}
	for _, tc := range []struct {
		name string
		rs   *model.RuleSet
		left counts
		kept int
	}{
		{"a parameter of rust", sourceSet("rust", param), counts{"kind: param of rust": 1}, 0},
		{"a parameter beside a type of another label", sourceSet("go", param,
			model.Source{Kind: model.KindParamType, Type: "a.T", Labels: []string{"file_content"}}),
			counts{"kind: param beside a broad rule": 1}, 1},
		{"a marker of another language", sourceSet("dart", model.Source{Kind: model.KindParam, Marker: "m*", Match: model.MatchImplementations, Labels: user}),
			counts{"marker of dart": 1}, 0},
		{"a bound of the implementations", sourceSet("go", model.Source{Kind: model.KindParam, Marker: "m*", Match: model.MatchImplementations, MaxImplementations: 3, Labels: user}),
			counts{"max_implementations": 1}, 0},
		{"implementations of a function", sourceSet("go", model.Source{Kind: model.KindCallResult, Symbol: "(a.I).M", Match: model.MatchImplementations, Labels: user}),
			counts{"match": 1}, 0},
		{"out beside a result", sourceSet("go", model.Source{Kind: model.KindCallResult, Symbol: "a.F", Labels: user},
			model.Source{Kind: model.KindCallResult, Symbol: "a.F", Out: []int{0}, Labels: user}),
			counts{"out beside a result": 1}, 1},
		// the labels of a row that is left out are not given to the row of the field that stays
		{"every field that is left out", sourceSet("go", model.Source{Provenance: model.Provenance{Origin: model.OriginGenerated}, Kind: model.KindField, Field: "a.T.*", Labels: []string{"file_content"}},
			model.Source{Kind: model.KindField, Field: "a.T.F", Labels: user}),
			counts{"origin generated": 1}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			all, read := convertAndRead(t, []*model.RuleSet{tc.rs})
			if !reflect.DeepEqual(all[0].left, tc.left) {
				t.Errorf("not converted: got %v, want %v", all[0].left, tc.left)
			}
			if got := len(read[0].Sources); got != tc.kept {
				t.Errorf("%d sources read, want %d", got, tc.kept)
			}
			for _, s := range read[0].Sources {
				if s.Kind == model.KindField && slices.Contains(s.Labels, "file_content") {
					t.Errorf("%s has the label of a row that is left out: %v", s.Field, s.Labels)
				}
			}
		})
	}
}

// "out beside a result" counts what the reader of model files refuses: where it comes to take both, this fails.
func TestModelFileCannotGiveAtResultAndArgument(t *testing.T) {
	set, err := modelfile.Load([]modelfile.File{{Name: "m.yaml", Data: []byte("model: a/b\nlanguage: go\nentries:\n- function: a.F\n" +
		"  value_from: [{label: http.request, at: result}, {label: http.request, at: arg0}]\n")}})
	if err != nil {
		t.Fatal(err)
	}
	layered, err := set.Layer(modelfile.Options{})
	if err == nil {
		_, err = layered.RuleSet(modelfile.FileID{Name: "m.yaml"})
	}
	if err == nil {
		t.Error("a function that gives values at a result and at an argument was read")
	}
}
