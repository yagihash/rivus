package report

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// jsonIndent is the indentation of one level of the JSON that rivus writes.
const jsonIndent = "  "

// WriteJSON writes v as the JSON of rivus: indented, with <, > and & as they are, and a newline at the end.
//
// The large lists of a *Report and a *QueryResult are written one element at a time: json.Encoder holds the whole
// document twice (compact and indented) before it writes, which for many findings is several times what the analysis
// held. The bytes are the same as those of json.Encoder. Any other value is written by json.Encoder.
func WriteJSON(w io.Writer, v any) error {
	// The document is encoded with each large list replaced by one null, and the elements go where the null is.
	switch r := v.(type) {
	case *Report:
		shell := *r
		return writeLists(w, &shell,
			listOf("sites", &shell.Sites),
			listOf("findings", &shell.Findings),
			listOf("uncertainties", &shell.Uncertainties),
			listOf("suppressions", &shell.Suppressions))
	case *QueryResult:
		shell := *r
		return writeLists(w, &shell, listOf("findings", &shell.Findings))
	}
	return newEncoder(w, "").Encode(v)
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

// writeLists writes shell, and in the place of the null of each list its elements. The lists are in the order of
// the fields of shell.
func writeLists(w io.Writer, shell any, lists ...jsonList) error {
	var doc bytes.Buffer
	if err := newEncoder(&doc, "").Encode(shell); err != nil {
		return err
	}
	rest := doc.Bytes()
	out := bufio.NewWriterSize(w, 64<<10)
	var elem bytes.Buffer
	enc := newEncoder(&elem, jsonIndent+jsonIndent)
	for _, l := range lists {
		if l.n == 0 {
			continue
		}
		// Only a key of the top level follows a newline and exactly one indent: a string holds no raw newline.
		head := "\n" + jsonIndent + `"` + l.key + `": [` + "\n" + jsonIndent + jsonIndent
		before, after, found := bytes.Cut(rest, []byte(head+"null"))
		if !found {
			return fmt.Errorf("the list %q is not in the document", l.key)
		}
		// an error of out stays in it: WriteString and Flush return it
		out.Write(before)
		out.WriteString(head)
		for i := range l.n {
			elem.Reset()
			if err := enc.Encode(l.elem(i)); err != nil {
				return err
			}
			if i > 0 {
				out.WriteString(",\n" + jsonIndent + jsonIndent)
			}
			if _, err := out.Write(bytes.TrimSuffix(elem.Bytes(), []byte("\n"))); err != nil {
				return err
			}
		}
		rest = after
	}
	out.Write(rest)
	return out.Flush()
}
