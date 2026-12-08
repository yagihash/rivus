package main

import (
	"reflect"
	"strings"
	"testing"
)

// rivus-bench v0.7.0 added `flow_implicit_calls` (the implicit-call kinds that only the value-flow bodies of a combo make). It is a field of the table
// rows of rivus-bench (templates/<lang>/rows/*.json, and a column of its coverage), not of the truth rows: the kinds of the implicit calls a combo
// makes are already the `kind` of its `implicit: true` calls rows, which benchcmp classifies as it does every implicit row. benchcmp does not use it.
// A truth row that carried it (or any field benchcmp does not know) is read as if the field were not there: these tests pin that.
const flowImplicitCalls = `,"flow_implicit_calls":["sync-star-iterate"]`

// withField puts the field before the closing brace of every line of in that is not blank.
func withField(in, field string) string {
	var b strings.Builder
	for _, l := range strings.SplitAfter(in, "\n") {
		if t := strings.TrimRight(l, "\n"); strings.HasSuffix(t, "}") {
			l = strings.TrimSuffix(t, "}") + field + "}" + strings.TrimPrefix(l, t)
		}
		b.WriteString(l)
	}
	return b.String()
}

func TestComboFlowImplicitCallsIgnored(t *testing.T) {
	flow := `{"combo":"dart-yieldstatement--yield@call","ctx":"call","fixture":"yieldstatement--yield","flow":false,"func":"ctrl_1__call","hops":[{"callee":"fixture.dart:163:6 ctxCallC","edge":"arg-param","site":"fixture.dart:182:3"}],"id":"ctrl-1--call","implicit":false,"sink":"fixture.dart:176:3","source":"fixture.dart:181:16","type":"int"}
{"combo":"dart-yieldstatement--yield@file","ctx":"file","fixture":"yieldstatement--yield","flow":true,"func":"flow_yield_value__file","hops":[],"id":"flow-yield-value--file","implicit":false,"sink":"carrier.part.dart:9:3","source":"fixture.dart:58:16","type":"int"}
`
	calls := `{"callee":"carrier.part.dart:21:17 gen","combo":"dart-yieldstatement--yield@file","ctx":"file","fixture":"yieldstatement--yield","implicit":true,"kind":"sync-star-iterate","site":"carrier.part.dart:29:19","via":"std","via_syntax":"sync-star-iteration"}
{"callee":"fixture.dart:15:17 gen","combo":"dart-yieldstatement--yield@call","ctx":"call","fixture":"yieldstatement--yield","implicit":false,"site":"fixture.dart:22:19"}
`
	with := withField(flow, flowImplicitCalls)
	if with == flow || strings.Count(with, "flow_implicit_calls") != 2 {
		t.Fatalf("withField did not add the field to every line:\n%s", with)
	}

	wantFlow, err := ParseTruth(strings.NewReader(flow))
	if err != nil {
		t.Fatal(err)
	}
	gotFlow, err := ParseTruth(strings.NewReader(with))
	if err != nil {
		t.Fatalf("a flow row with flow_implicit_calls: %v", err)
	}
	if len(gotFlow) != 2 || !reflect.DeepEqual(gotFlow, wantFlow) {
		t.Errorf("flow rows with flow_implicit_calls = %+v, want %+v", gotFlow, wantFlow)
	}

	wantCalls, err := ParseCallTruth(strings.NewReader(calls))
	if err != nil {
		t.Fatal(err)
	}
	gotCalls, err := ParseCallTruth(strings.NewReader(withField(calls, flowImplicitCalls)))
	if err != nil {
		t.Fatalf("a calls row with flow_implicit_calls: %v", err)
	}
	if len(gotCalls) != 2 || !reflect.DeepEqual(gotCalls, wantCalls) {
		t.Errorf("calls rows with flow_implicit_calls = %+v, want %+v", gotCalls, wantCalls)
	}

	for name, in := range map[string]string{"flow": flow, "calls": calls} {
		want, err := readComboTags([]byte(in))
		if err != nil {
			t.Fatal(err)
		}
		got, err := readComboTags([]byte(withField(in, flowImplicitCalls)))
		if err != nil {
			t.Fatalf("%s: tags of a row with flow_implicit_calls: %v", name, err)
		}
		if len(got) != 2 || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: tags with flow_implicit_calls = %+v, want %+v", name, got, want)
		}
	}
}
