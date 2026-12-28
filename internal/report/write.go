package report

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/yagihash/rivus/internal/runlimit"
)

// jsonIndent is the indentation of one level of the JSON that rivus writes.
const jsonIndent = "  "

// WriteJSON writes v as the JSON of rivus: indented, with <, > and & as they are, and a newline at the end.
//
// The large lists of a *Report and a *QueryResult are written one element at a time: json.Encoder holds the whole
// document twice (compact and indented) before it writes, which for many findings is several times what the analysis
// held. The bytes are the same as those of json.Encoder. Any other value is written by json.Encoder.
func WriteJSON(w io.Writer, v any) error {
	return WriteJSONUntil(w, v, nil, "")
}

// WriteJSONUntil is WriteJSON of a result whose findings a limit of the run can end: stop (nil: none) is looked at before
// each finding of a *Report or a *QueryResult. When it says to stop, the findings left are not written and v is marked
// (MarkCut, with stage as the stage of the run), so that what comes after the list in the document says so.
func WriteJSONUntil(w io.Writer, v any, stop runlimit.Check, stage string) error {
	// The document is encoded with each large list replaced by one null, and the elements go where the null is.
	var doc func() (any, []jsonList)
	var mark func(Cut)
	switch r := v.(type) {
	case *Report:
		mark = r.MarkCut
		doc = func() (any, []jsonList) {
			shell := *r
			return &shell, []jsonList{
				listOf("sites", &shell.Sites),
				listOf("findings", &shell.Findings),
				listOf("uncertainties", &shell.Uncertainties),
				listOf("suppressions", &shell.Suppressions),
				listOf("already_checked", &shell.AlreadyChecked)}
		}
	case *QueryResult:
		mark = r.MarkCut
		doc = func() (any, []jsonList) {
			shell := *r
			return &shell, []jsonList{listOf("findings", &shell.Findings)}
		}
	default:
		return newEncoder(w, "").Encode(v)
	}
	if stop != nil {
		plain := doc
		doc = func() (any, []jsonList) {
			shell, lists := plain()
			for i := range lists {
				if lists[i].key == "findings" {
					lists[i].stop = stop
					lists[i].cut = func(written int, byMemory bool) {
						mark(Cut{Dest: "the report", Written: written, Total: lists[i].n, ByMemory: byMemory, Stage: stage})
					}
				}
			}
			return shell, lists
		}
	}
	return writeLists(w, doc)
}

func newEncoder(w io.Writer, prefix string) *json.Encoder {
	enc := json.NewEncoder(w)
	enc.SetIndent(prefix, jsonIndent)
	enc.SetEscapeHTML(false)
	return enc
}

// jsonList is a list of the top level of a document that is written by elements.
type jsonList struct {
	key  string
	n    int
	elem func(int) any
	// stop ends the list before an element, and cut is then told how many were written (both nil: the whole list)
	stop runlimit.Check
	cut  func(written int, byMemory bool)
}

// listOf takes the elements of *field and leaves one null in their place. An empty or nil list stays as it is, and
// the encoder writes it (or leaves it out) by the field's tag.
func listOf[T any](key string, field *[]*T) jsonList {
	elems := *field
	if len(elems) > 0 {
		*field = []*T{nil}
	}
	return jsonList{key: key, n: len(elems), elem: func(i int) any { return elems[i] }}
}

// writeLists writes the document that doc gives, and in the place of the null of each list its elements. The lists
// are in the order of the fields of the document. After a list that was cut, doc is asked again, and what follows the
// list is written from what it gives then: a cut changes what comes after.
func writeLists(w io.Writer, doc func() (any, []jsonList)) error {
	var buf bytes.Buffer
	encode := func() ([]jsonList, error) {
		shell, lists := doc()
		buf.Reset()
		// the lists take the elements out of shell, so shell is encoded after them
		return lists, newEncoder(&buf, "").Encode(shell)
	}
	lists, err := encode()
	if err != nil {
		return err
	}
	rest := buf.Bytes()
	out := bufio.NewWriterSize(w, 64<<10)
	var elem bytes.Buffer
	enc := newEncoder(&elem, jsonIndent+jsonIndent)
	// Only a key of the top level follows a newline and exactly one indent: a string holds no raw newline.
	headOf := func(key string) string {
		return "\n" + jsonIndent + `"` + key + `": [` + "\n" + jsonIndent + jsonIndent
	}
	for li := 0; li < len(lists); li++ {
		l := lists[li]
		if l.n == 0 {
			continue
		}
		head := headOf(l.key)
		before, after, found := bytes.Cut(rest, []byte(head+"null"))
		if !found {
			return fmt.Errorf("the list %q is not in the document", l.key)
		}
		// an error of out stays in it: WriteString and Flush return it
		out.Write(before)
		written, byMemory := 0, false
		for ; written < l.n; written++ {
			if l.stop != nil {
				var stop bool
				if stop, byMemory = l.stop(); stop {
					break
				}
			}
			elem.Reset()
			if err := enc.Encode(l.elem(written)); err != nil {
				return err
			}
			if written == 0 {
				out.WriteString(head)
			} else {
				out.WriteString(",\n" + jsonIndent + jsonIndent)
			}
			if _, err := out.Write(bytes.TrimSuffix(elem.Bytes(), []byte("\n"))); err != nil {
				return err
			}
		}
		if written == 0 {
			// an empty list, as the encoder writes it
			out.WriteString(strings.TrimRight(head, " \n"))
			after = bytes.TrimPrefix(after, []byte("\n"+jsonIndent))
		}
		rest = after
		if written < l.n {
			l.cut(written, byMemory)
			// the lists after this one, and what follows them, as they are now
			if lists, err = encode(); err != nil {
				return err
			}
			_, rest, found = bytes.Cut(buf.Bytes(), []byte(head+"null"))
			if !found {
				return fmt.Errorf("the list %q is not in the document", l.key)
			}
			if written == 0 {
				rest = bytes.TrimPrefix(rest, []byte("\n"+jsonIndent))
			}
		}
	}
	out.Write(rest)
	return out.Flush()
}
