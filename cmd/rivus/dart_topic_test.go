package main

import (
	"regexp"
	"strings"
	"testing"
)

// The routing of an event bus by topic, as Dart code has it (`if (e.topic == ev.topic) e.sub.handle(ev)`): testdata/dart/cases/topic.
// A case is a function with a source; its name ends in F (the flow is real: there must be a finding), C (there must be none) or X
// (there is none to be had, and rivus still reports one: a known false positive; the case is renamed C when the finding goes).
// Both without and with -numeric-taint.
//
// Which fields hold constants is a fact of the whole program, so a topic that is not a constant has a fixture of its own
// (topic_event, topic_sub, topic_source, topic_dynamic, topic_sdk): in one program it would turn every case into a flow that stays.
func TestDartTopicRouting(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"topic", "topic_event", "topic_sub", "topic_source", "topic_dynamic", "topic_sdk", "topic_sdk_control"} {
		t.Run(name, func(t *testing.T) { t.Parallel(); runDartTopic(t, name) })
	}
}

func runDartTopic(t *testing.T, name string) {
	fx := dartFixture(t, name)
	src := fx.read(t, "topic.dart")
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sourceFuncs(fx.analyze(t, flags))
		cases := 0
		for _, m := range regexp.MustCompile(`(?m)^void (\w+[FCX])\(`).FindAllStringSubmatch(src, -1) {
			cases++
			if want := !strings.HasSuffix(m[1], "C"); seen[m[1]] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, m[1], seen[m[1]], want)
			}
		}
		if cases < 1 || (name == "topic" && cases < 9) {
			t.Errorf("%v: only %d cases read from the fixture", flags, cases)
		}
	}
}
