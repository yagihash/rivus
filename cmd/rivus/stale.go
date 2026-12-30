package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/yagihash/rivus/internal/graphdb"
)

// exitStale is the exit code of a question put to a graph file that was made from other input than there is now. It is none of the
// others in use (0, 1, 2, 3, 4, 5, 10 and 11 of "skill check", 130).
const exitStale = 6

// staleError says that a graph file is old and that nothing was answered from it.
type staleError struct {
	path    string
	reasons []string
}

func (e *staleError) Error() string {
	msg := "this db was written from an older input (" + e.path + "). Write it again with: rivus index -db. To accept an old answer, add -stale: the answer then carries stale: true and the list of differences"
	if len(e.reasons) > 0 {
		msg += "\n  " + strings.Join(e.reasons, "\n  ")
	}
	return msg
}

// registerStale defines -stale of the commands that read a graph file.
func registerStale(fs *flag.FlagSet) *bool {
	b := fs.Bool("stale", false, "answer from a graph file that is old (made from other source or settings), marked \"stale\": true with the differences; without it an old file is refused")
	usual(fs, "stale")
	describe(fs, "stale", flagInfo{Not: "what to do with an old file: answer from it, marked, in place of refusing; the answer is the file's"})
	return b
}

// checkGraphFresh holds the input a graph file was made from against the input there is now, every time the file is read: the
// source (the files and the list of the files), the flags, the rules, the version of rivus, and the versions of the IR and of the
// layers. The directory is -C, or the one the file recorded. The same check is "graph info -C"'s: the result is in snap (Fresh,
// Reasons, Stale). An old file is refused with a staleError, unless allow (-stale). A doubt (the directory is gone, the key cannot
// be made) is old: a false "old" costs the time of an index, a false "fresh" is a wrong answer.
func checkGraphFresh(fs *flag.FlagSet, db *graphdb.DB, path string, o *analyzeOpts, info *graphdb.Info, allow bool, snap *snapshot) error {
	reasons := info.VersionDifferences()
	// A file made from an IR stream (-ir) has the stream as its input, not a directory: the path is in the key it recorded, and
	// it is only hashed.
	fromIR := o.irFile != ""
	stored, keyErr := db.KeyParts()
	if o.irFile == "" && keyErr == nil {
		if p := stored.Config["flags.ir"]; p != "" {
			o.irFile, fromIR = p, true
		}
	}
	if !o.dirSet {
		o.dir = info.Dir
	}
	if o.dir == "" && !fromIR {
		reasons = append(reasons, "the directory the file was made from is not recorded: pass -C <dir>")
	} else if fi, err := os.Stat(o.dir); (err != nil || !fi.IsDir()) && !fromIR {
		reasons = append(reasons, fmt.Sprintf("the directory %s cannot be read: pass -C <dir>", o.dir))
	} else {
		adoptStoredFlags(fs, info.Flags)
		err := keyErr
		if err == nil {
			err = verifySnapshot(stored, path, o, storedPatterns(info.Flags), snap)
		}
		if err != nil {
			reasons = append(reasons, "the key could not be made again: "+err.Error())
		}
	}
	reasons = append(reasons, snap.Reasons...)
	if len(reasons) == 0 && snap.Fresh != nil && *snap.Fresh {
		return nil
	}
	fresh := false
	snap.Verified, snap.Fresh, snap.Stale, snap.Reasons = true, &fresh, true, reasons
	if !allow {
		return &staleError{path: path, reasons: reasons}
	}
	return nil
}

// checkDBFresh opens the file at path and checks it, for the commands that have no use for the file itself. It returns the
// differences when the file is old and allowed.
func checkDBFresh(fs *flag.FlagSet, o *analyzeOpts, path string, allow bool) ([]string, error) {
	db, err := graphdb.Open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	info, err := db.Head()
	if err != nil {
		return nil, err
	}
	var snap snapshot
	if err := checkGraphFresh(fs, db, path, o, info, allow, &snap); err != nil {
		return nil, err
	}
	return snap.Reasons, nil
}
