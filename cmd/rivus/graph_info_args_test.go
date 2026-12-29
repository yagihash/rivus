package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// With -C the arguments of "graph info" are the package patterns that the file is held against, so they are not said to be
// ignored: they change the answer.
func TestGraphInfoWithDirReadsItsArguments(t *testing.T) {
	t.Parallel()
	app, _ := graphProject(t)
	runIn(t, binary, app, nil, "index", "-db", "g.db", "./...")
	for _, c := range []struct {
		args  []string
		fresh bool
	}{
		{nil, true},
		{[]string{"./..."}, true},
		{[]string{"nosuch"}, false},
	} {
		cmd := exec.Command(binary, append([]string{"graph", "info", "-db", "g.db", "-C", "."}, c.args...)...)
		cmd.Dir = app
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%v: %v\n%s", c.args, err, stderr.String())
		}
		var info graphInfo
		if err := json.Unmarshal(out, &info); err != nil {
			t.Fatalf("%v: %v\n%s", c.args, err, out)
		}
		if info.Snapshot.Fresh == nil || *info.Snapshot.Fresh != c.fresh {
			t.Errorf("%v: snapshot %+v, want fresh %v", c.args, info.Snapshot, c.fresh)
		}
		if strings.Contains(stderr.String(), "ignored") {
			t.Errorf("%v: %s", c.args, stderr.String())
		}
	}
}
