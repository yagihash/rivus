package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
)

// The check that loosen.json does not gather entries: an entry works only in the pull request it names, so after the merge it is dead. A change of the
// file must drop the entries of the other pull requests. A change that leaves the file as the base has it is not judged, so that what an earlier pull
// request left behind does not fail it. Nothing here loosens: which entry is for this pull request is what appliesTo says, as for the -base check.

// loosenCheckMain is `benchcmp loosen-check`.
func loosenCheckMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("loosen-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	loosenPath := fs.String("loosen", defaultLoosenPath, "loosen.json of the change")
	basePath := fs.String("base", "", "loosen.json of the base commit (empty: the base has none)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "benchcmp loosen-check: it takes no arguments")
		return 2
	}
	if err := checkLoosenEntries(stdout, *loosenPath, *basePath, os.Getenv("PR_NUMBER"), os.Getenv("BASE_SHA")); err != nil {
		fmt.Fprintln(stderr, "benchcmp loosen-check:", err)
		return 1
	}
	return 0
}

// checkLoosenEntries fails when the change writes loosen.json and an entry of it is not for this pull request.
func checkLoosenEntries(w io.Writer, loosenPath, basePath, prNumber, baseSHA string) error {
	now, err := os.ReadFile(loosenPath)
	if err != nil {
		return err
	}
	if basePath != "" {
		base, err := os.ReadFile(basePath)
		if err != nil {
			return err
		}
		if bytes.Equal(base, now) {
			fmt.Fprintln(w, "loosen.json: not changed by this pull request: not checked")
			return nil
		}
	}
	items, err := readLoosen(loosenPath)
	if err != nil {
		return err
	}
	left := 0
	for i, it := range items {
		if !it.appliesTo(prNumber, baseSHA) {
			left++
			// quoted: the text comes from the file of the change and goes to the log of CI, which reads commands from the start of a line
			fmt.Fprintf(w, "  entry %d is not for this pull request: %q\n", i+1, it.String())
		}
	}
	if left > 0 {
		return fmt.Errorf("remove the %d entries of other pull requests from scripts/bench/loosen.json (an entry is dead once its pull request has merged)", left)
	}
	fmt.Fprintf(w, "loosen.json: %d entries, all for this pull request\n", len(items))
	return nil
}
