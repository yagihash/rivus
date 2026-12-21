package main

import (
	"encoding/json"
	"fmt"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// EXPERIMENT (not for main): RIVUS_EXP_STD_REPLACED=1 declares every package of the Go standard library as
// body-replaced, so the generic instantiations and the methods of std types that go/ssa builds are left out and
// the models alone stand for the standard library.
func expStdReplacedSet() (*model.RuleSet, error) {
	if os.Getenv("RIVUS_EXP_STD_REPLACED") != "1" {
		return nil, nil
	}
	out, err := exec.Command("go", "list", "std").Output()
	if err != nil {
		return nil, fmt.Errorf("go list std: %w", err)
	}
	rs := &model.RuleSet{Origin: "exp-std", DefaultOrigin: model.OriginHuman}
	for _, p := range strings.Fields(string(out)) {
		rs.BodyReplaced = append(rs.BodyReplaced, model.BodyReplaced{Package: p, Reason: "experiment: std bodies left out"})
	}
	return rs, nil
}

// RIVUS_EXP_STD_LOG=<file> appends, per analysis, one JSON line: the functions whose body was left out (counted by
// package), the symbols of the calls that got unmodeled_library_call, and the 20 of stats.unmodeled_top.
var expDroppedIDs = map[string]bool{}

func expDropped(id string) {
	if os.Getenv("RIVUS_EXP_STD_LOG") != "" {
		expDroppedIDs[id] = true
	}
}

func expNoteReplaced(_ []report.BodyReplacedPackage) {}

func expLog(rep *report.Report, res *taint.Result) {
	path := os.Getenv("RIVUS_EXP_STD_LOG")
	if path == "" || res == nil {
		return
	}
	unm := map[string]int{}
	for _, u := range res.Uncertainties {
		if u.Kind == taint.KindUnmodeledLibraryCall {
			unm[u.Symbol]++
		}
	}
	for _, f := range res.Findings {
		for _, u := range f.Uncertainties {
			if u.Kind == taint.KindUnmodeledLibraryCall {
				unm["F:"+u.Symbol]++
			}
		}
	}
	dropped := make([]string, 0, len(expDroppedIDs))
	for id := range expDroppedIDs {
		dropped = append(dropped, id)
	}
	sort.Strings(dropped)
	cwd, _ := os.Getwd()
	line, err := json.Marshal(map[string]any{
		"cwd": cwd, "findings": len(res.Findings), "unmodeled": unm, "top": res.Stats.UnmodeledTop,
		"dropped": dropped, "args": os.Args[1:],
	})
	if err != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(append(line, '\n'))
}
