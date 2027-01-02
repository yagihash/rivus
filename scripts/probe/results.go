package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/yagihash/rivus/internal/probe"
)

// results opens the file of -json to add a line for each package. With resume, it gives the reports that the file has,
// and leaves only their lines in it: a line that a stopped run left unfinished goes, and so does a package that failed or
// could not be loaded, which is tried again.
func results(path string, resume bool) (*os.File, map[string]probe.PackageReport, error) {
	if !resume {
		f, err := os.Create(path)
		return f, nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, nil, err
	}
	have := map[string]probe.PackageReport{}
	var kept []byte
	for n, line := 1, data; ; n++ {
		one, rest, ended := bytes.Cut(line, []byte("\n"))
		if !ended {
			// only what can be the beginning of a line that a run writes goes
			if start := []byte(`{"Package":`); !bytes.HasPrefix(one, start) && !bytes.HasPrefix(start, one) {
				return nil, nil, fmt.Errorf("%s:%d: no report of a package", path, n)
			}
			break
		}
		var r probe.PackageReport
		err := json.Unmarshal(one, &r)
		if err == nil {
			err = r.Check()
		}
		if err != nil {
			return nil, nil, fmt.Errorf("%s:%d: no report of a package: %w", path, n, err)
		}
		if r.Outcome != probe.NotLoaded && r.Outcome != probe.Failed {
			have[r.Package] = r
			kept = append(append(kept, one...), '\n')
		}
		line = rest
	}
	// through another file, so that a run that is stopped here loses nothing
	if err := os.WriteFile(path+".tmp", kept, 0o644); err != nil {
		return nil, nil, err
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		return nil, nil, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o644)
	return f, have, err
}
