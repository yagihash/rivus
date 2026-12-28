package modelfile

import (
	"reflect"
	"slices"
)

// A row that several bundled files have says what all of them say, but each of them is turned into the rules of what it
// says itself: which file a rule is in decides what a flag leaves out and whether a file only replaces bodies.

// factKind is which rules of a function or a type the facts of a part make.
type factKind int

const (
	sourceFacts factKind = iota // value_from and callbacks
	sinkFacts                   // used_as
	moveFacts                   // everything else: it is about the propagator or the sanitizers of the function
	factKinds
)

// byKind is what the effects say of each kind. moveFacts is what is left of e, so that a key that Effects gets stays
// with it, where lowering.row refuses what it does not know.
func byKind(e Effects) (out [factKinds]Effects) {
	sources, moves := &out[sourceFacts], e
	for _, u := range e.ValueFrom {
		if !marksStoredData(u) {
			sources.ValueFrom = append(sources.ValueFrom, u)
		}
	}
	moves.ValueFrom = slices.DeleteFunc(slices.Clone(e.ValueFrom), func(u SourceUse) bool { return !marksStoredData(u) })
	if len(moves.ValueFrom) == 0 {
		moves.ValueFrom = nil
	}
	sources.ValueFromNone, moves.ValueFromNone = e.ValueFromNone, 0
	sources.Callbacks, moves.Callbacks = e.Callbacks, nil
	out[sinkFacts].UsedAs, moves.UsedAs = e.UsedAs, nil
	out[moveFacts] = moves
	return out
}

func says(e Effects) bool { return !reflect.ValueOf(e).IsZero() }

// share is what the rules of one file are made of, of a row.
type share struct {
	Row
	named  bool // the sinks that rules name by the function are of this file
	shared bool // several files have the row, so this is not the whole of it
}

// shareOf is the share of the file in the row, or false where none of the rows in use is the file's. The file has its
// own items. What an `extend` adds goes to each file that says a fact of the same kind, or else to the first file that
// has the row: a check has to be where the move is that it covers, and a sink must not make sinks of a file that has
// none. The sinks that rules name by the function go to one file, the first that has a use of its own, or else the first.
func shareOf(row *Row, file FileID) (share, bool) {
	// most rows have nothing of the file, and are told apart before anything is made
	if !slices.ContainsFunc(row.Parts, func(p RowPart) bool { return p.File == file && (!p.Extend || row.Alone) }) {
		return share{}, false
	}
	var files []FileID // of the base parts, which are in the order of the files
	own := map[FileID][]RowPart{}
	said := map[FileID]*[factKinds]bool{}
	for _, p := range row.Parts {
		if p.Extend && !row.Alone {
			continue
		}
		if said[p.File] == nil {
			files, said[p.File] = append(files, p.File), &[factKinds]bool{}
		}
		own[p.File] = append(own[p.File], p)
		for k, e := range byKind(p.Effects) {
			said[p.File][k] = said[p.File][k] || says(e)
		}
	}
	if len(files) == 1 {
		return share{Row: *row, named: true}, true
	}
	takers := func(k factKind) []FileID {
		var out []FileID
		for _, f := range files {
			if said[f][k] {
				out = append(out, f)
			}
		}
		if len(out) == 0 {
			return files[:1]
		}
		return out
	}
	out := share{Row: Row{ChangeTarget: row.ChangeTarget, Kind: row.Kind, Parts: own[file], Alone: row.Alone},
		named: takers(sinkFacts)[0] == file, shared: true}
	for _, p := range row.Parts {
		if !p.Extend || row.Alone && p.File == file {
			continue
		}
		var taken Effects
		for k, e := range byKind(p.Effects) {
			if row.Alone {
				// the file has its own parts; what stands on a move (a check, a key of the row) stands on its moves too
				if factKind(k) != moveFacts {
					continue
				}
				e.Moves, e.Calls = Moves{}, nil
			}
			if says(e) && slices.Contains(takers(factKind(k)), file) {
				add(&taken, e)
			}
		}
		taken.AddsCheck = slices.DeleteFunc(slices.Clone(taken.AddsCheck), func(c CheckUse) bool {
			return !checkBelongs(row, c, file)
		})
		if len(taken.AddsCheck) == 0 {
			taken.AddsCheck = nil
		}
		if says(taken) {
			p.Effects = taken
			out.Parts = append(out.Parts, p)
		}
	}
	if row.Alone && row.Kind == RowFunction {
		// what the share has nothing to stand on for is not unused: the file that has the move takes it
		dropUnmoved(out.Parts, func(Ref, string) {})
	}
	return out, true
}

// add puts the fields of from that are set into into. The kinds of byKind set different fields, but for ValueFrom,
// whose two parts add up.
func add(into *Effects, from Effects) {
	values := append(into.ValueFrom, from.ValueFrom...)
	v, f := reflect.ValueOf(into).Elem(), reflect.ValueOf(from)
	for i := range f.NumField() {
		if !f.Field(i).IsZero() {
			v.Field(i).Set(f.Field(i))
		}
	}
	into.ValueFrom = values
}

// checkBelongs says whether a check that an `extend` adds goes to the file: a move of the row in the file, its own or an
// added one, reaches the place. A check that reaches no move of any file is refused with the whole row (lowering.judge),
// and a row that is Alone does not have it (leaveOutUnmoved).
func checkBelongs(row *Row, c CheckUse, file FileID) bool {
	return slices.ContainsFunc(row.Parts, func(p RowPart) bool {
		return (p.Extend || p.File == file) && movesTo(p.Effects, c.At)
	})
}
