package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/graphq"
)

type graphPlacesCmd struct {
	o             analyzeOpts
	graph         *string
	pretty, stale *bool
}

func graphPlacesFlags(fs *flag.FlagSet) *graphPlacesCmd {
	c := &graphPlacesCmd{o: newAnalyzeOpts()}
	c.o.register(fs)
	c.graph = registerGraphFile(fs)
	c.stale = registerStale(fs)
	c.pretty = fs.Bool("pretty", false, "indent the JSON")
	sidesOf(fs).header = "usage: rivus graph places [flags] <FILE>\n\nFILE (\"-\": standard input) has one file:line or file:line:col on each line; the answer is the function each is in, with its code.\n\nflags:\n"
	usual(fs, "db", "pretty")
	kind(fs, "file", "db")
	return c
}

func runGraphPlaces(args []string) error {
	fs := flag.NewFlagSet("graph places", flag.ExitOnError)
	c := graphPlacesFlags(fs)
	prepareFlags(fs, args)
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	o := &c.o
	if *c.graph == "" && !o.dirSet {
		return fmt.Errorf("graph places needs -db <file>, or -C <dir> to find the file in the cache")
	}
	if len(positional) != 1 {
		return fmt.Errorf("graph places needs one FILE of places (\"-\" for standard input)")
	}
	places, err := readPlaces(positional[0])
	if err != nil {
		return err
	}
	path, err := graphFile(*c.graph, o)
	if err != nil {
		return err
	}
	db, err := graphdb.Open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	info, err := db.Info()
	if err != nil {
		return err
	}
	snap := snapshot{SourceHash: info.SourceHash, CreatedAt: info.CreatedAt, RivusVersion: info.RivusVersion}
	if err := checkGraphFresh(fs, db, path, o, info, *c.stale, &snap); err != nil {
		return err
	}
	res, err := graphq.New(db).Places(places)
	if err != nil {
		return err
	}
	if snap.Stale {
		w := "the graph file is stale: it was made from other source or settings; lines and functions are those of the old source"
		if len(snap.Reasons) > 0 {
			w += " (" + snap.Reasons[0] + ")"
		}
		res.Warnings = append(res.Warnings, w)
	}
	if err := quoteCode(db, o.dir, res); err != nil {
		return err
	}
	escapePlaces(res, &snap)
	res.Snapshot = snap
	if *c.pretty {
		return writeJSON(os.Stdout, res)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	return enc.Encode(res)
}

// maxBadPlaces is how many of the unreadable lines of the input an error names.
const maxBadPlaces = 10

// readPlaces reads the places of a file ("-": standard input). Blank lines are skipped; any other line that is not a
// position fails the whole input, with its line number.
func readPlaces(name string) ([]graphq.Place, error) {
	var r io.Reader = os.Stdin
	if name != "-" {
		f, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	}
	var places []graphq.Place
	var bad []error
	more := 0
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		s := sc.Text()
		if n == 1 {
			s = strings.TrimPrefix(s, "\ufeff")
		}
		if s = strings.TrimSpace(s); s == "" {
			continue
		}
		p, err := graphq.ParsePlace(s)
		if err != nil {
			if len(bad) < maxBadPlaces {
				bad = append(bad, fmt.Errorf("line %d: %w", n, err))
			} else {
				more++
			}
			continue
		}
		p.InputLine = n
		places = append(places, p)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("line %d: %w", n+1, err)
	}
	if len(bad) > 0 {
		if more > 0 {
			bad = append(bad, fmt.Errorf("and %d more lines", more))
		}
		return nil, fmt.Errorf("graph places: bad input:\n%w", errors.Join(bad...))
	}
	if len(places) == 0 {
		return nil, fmt.Errorf("graph places: the input has no place")
	}
	return places, nil
}

// sourceFile is a file of the graph as it is now: its lines, when it is the one the graph was made from, else why not.
type sourceFile struct {
	lines []string
	why   string
}

func readSource(db *graphdb.DB, root, name string) (sourceFile, error) {
	sum, err := db.FileSum(name)
	if err != nil {
		return sourceFile{}, err
	}
	if sum == "" {
		return sourceFile{why: "the graph has no hash of the file, so what is there now cannot be told to be its source"}, nil
	}
	p := filepath.FromSlash(name)
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	// only a regular file is opened: a pipe would block
	st, err := os.Stat(p)
	if err == nil && !st.Mode().IsRegular() {
		err = fmt.Errorf("%s is not a regular file", p)
	}
	var b []byte
	if err == nil {
		b, err = os.ReadFile(p)
	}
	if err != nil {
		return sourceFile{why: "the file cannot be read: " + err.Error()}, nil
	}
	if h := sha256.Sum256(b); hex.EncodeToString(h[:]) != sum {
		return sourceFile{why: "the file has changed since the graph was made (its sha256 differs)"}, nil
	}
	return sourceFile{lines: strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")}, nil
}

// quoteCode fills the code of each bundle from the source under root, and says of a place that was not found that its file
// has changed, when it has.
func quoteCode(db *graphdb.DB, root string, res *graphq.PlacesResult) error {
	files := map[string]sourceFile{}
	source := func(name string) (sourceFile, error) {
		if f, ok := files[name]; ok {
			return f, nil
		}
		f, err := readSource(db, root, name)
		files[name] = f
		return f, err
	}
	for i := range res.Bundles {
		b := &res.Bundles[i]
		if b.File == "" || b.Line < 1 || b.EndLine < b.Line {
			b.CodeOmitted = "the graph does not say where the function ends (it has no source of its own)"
			continue
		}
		f, err := source(b.File)
		if err != nil {
			return err
		}
		switch {
		case f.why != "":
			b.CodeOmitted = f.why
		case b.EndLine > len(f.lines):
			b.CodeOmitted = "the function ends after the end of the file"
		default:
			b.Code = &graphq.Code{StartLine: b.Line, Text: strings.Join(f.lines[b.Line-1:b.EndLine], "\n")}
		}
	}
	for i := range res.NotFound {
		n := &res.NotFound[i]
		if n.File != "" {
			f, err := source(n.File)
			if err != nil {
				return err
			}
			if f.why != "" {
				n.Reason += "; " + f.why
			}
		}
	}
	return nil
}

// escapePlaces makes every text of the answer that comes from the graph file, the input or the source safe to show (-db may
// name a file that someone else made). It is last: the names are read as they are until then.
func escapePlaces(res *graphq.PlacesResult, snap *snapshot) {
	esc := func(texts ...*string) {
		for _, t := range texts {
			*t = sanitizeForTerminal([]byte(*t))
		}
	}
	each := func(list []string) {
		for i := range list {
			esc(&list[i])
		}
	}
	esc(&snap.SourceHash, &snap.CreatedAt, &snap.RivusVersion, &snap.Note)
	each(snap.Reasons)
	each(res.Warnings)
	for i := range res.Bundles {
		b := &res.Bundles[i]
		esc(&b.Function.ID, &b.Function.Symbol, &b.Function.At, &b.CodeOmitted)
		each(b.Function.Also)
		if b.Code != nil {
			esc(&b.Code.Text)
		}
		for j := range b.Places {
			p := &b.Places[j]
			esc(&p.Place)
			for k := range p.Calls {
				esc(&p.Calls[k].At, &p.Calls[k].Kind, &p.Calls[k].Callee)
			}
		}
	}
	for i := range res.NotFound {
		esc(&res.NotFound[i].Place, &res.NotFound[i].Reason)
	}
}
