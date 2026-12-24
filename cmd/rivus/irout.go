package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/yagihash/rivus/internal/lastguard"
)

// irOutFile is where `rivus index -ir-out` keeps the stream of the neutral IR that the extractor wrote, so that other runs can read the same
// stream with -ir and need no extractor of their own (the check of the drift between index and analyze extracts once, not three times). The
// file is what the extractor wrote, byte for byte (the same as `rivus debug extract` writes), made new on each run; a run that fails leaves none, and that
// of an earlier run is removed when a run starts (removeStaleIROut).
type irOutFile struct {
	f    *os.File
	path string
	o    *analyzeOpts
	lang string
	// release takes the file off the list of what the last guard removes
	release func()
}

// removeStaleIROut removes what an earlier run left in the file of -ir-out, so that a run that fails before its extractor starts does not leave it to be
// read as its own. Only a regular file is removed (never a device or a pipe that was named), and never the file that -ir reads.
func (o *analyzeOpts) removeStaleIROut() error {
	if o.irOut == "" {
		return nil
	}
	out, err := os.Lstat(o.irOut)
	if errors.Is(err, os.ErrNotExist) || err == nil && !out.Mode().IsRegular() {
		return nil
	}
	if err != nil {
		return fmt.Errorf("-ir-out: %w", err)
	}
	if o.irFile != "" {
		if in, err := os.Stat(o.irFile); err == nil && os.SameFile(in, out) {
			return nil
		}
	}
	if err := os.Remove(o.irOut); err != nil {
		return fmt.Errorf("-ir-out: %w", err)
	}
	return nil
}

// openIROut makes the file for the stream of lang's extractor. One run holds one stream: a project of two languages that need an extractor has two, and
// -ir-out cannot keep both in one file.
func (o *analyzeOpts) openIROut(lang string) (*irOutFile, error) {
	if o.irOutUsed != "" {
		return nil, fmt.Errorf("-ir-out: the IR of %s is in %s already, and one file holds the IR of one language (-lang names it)", o.irOutUsed, o.irOut)
	}
	f, err := os.Create(o.irOut)
	if err != nil {
		return nil, fmt.Errorf("-ir-out: %w", err)
	}
	release := lastguard.RemoveOnEnd(o.irOut)
	return &irOutFile{f: f, path: o.irOut, o: o, lang: lang, release: release}, nil
}

// close ends the file; a failed run (err not nil) removes it, so that a stream that was cut short is never read as a whole one. Only a stream
// that is kept counts as the run's (irOutUsed): a language whose extractor is missing and is skipped keeps none, and leaves the file to the next.
func (w *irOutFile) close(err error) error {
	defer w.release()
	cerr := w.f.Close()
	if err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(w.path)
		return err
	}
	w.o.irOutUsed = w.lang
	return nil
}

func (w *irOutFile) Write(p []byte) (int, error) { return w.f.Write(p) }

var _ io.Writer = (*irOutFile)(nil)
