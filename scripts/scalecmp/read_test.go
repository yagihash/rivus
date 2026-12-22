package main

import (
	"io"
	"runtime"
	"strings"
	"testing"
)

// repeated reads s n times.
type repeated struct {
	s    string
	n    int
	rest string
}

func (r *repeated) Read(p []byte) (int, error) {
	if r.rest == "" {
		if r.n == 0 {
			return 0, io.EOF
		}
		r.n, r.rest = r.n-1, r.s
	}
	c := copy(p, r.rest)
	r.rest = r.rest[c:]
	return c, nil
}

// The findings and the uncertainties of a large output are passed over, not held: reading one of 128 MiB allocates a small part of it.
func TestReadStageOfALargeOutput(t *testing.T) {
	const items = 64
	list := func(key string) io.Reader {
		item := `{"message":"` + strings.Repeat("x", 1<<20) + `","path":[{"a":"]}"}]},`
		return io.MultiReader(strings.NewReader(`"`+key+`":[`), &repeated{s: item, n: items}, strings.NewReader(`{}],`))
	}
	out := io.MultiReader(strings.NewReader(`{"schema_version":"x","target":{"rev":"a","dirty":[1]},`), list("findings"), list("uncertainties"),
		strings.NewReader(`"stats":{"duration_ms":7,"reanalyses":3,"summary_sizes":{"max":5}},"summary":{"findings":1,"memory_peak_bytes":99}}`+"\n"))
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	var st Stage
	_, err := readStage(&st, out)
	runtime.ReadMemStats(&after)
	if err != nil {
		t.Fatal(err)
	}
	if st.DurationMS != 7 || st.PeakMemoryBytes != 99 || st.Work["reanalyses"] != 3 || st.Work["summary_max"] != 5 {
		t.Errorf("stage: %+v", st)
	}
	if n := after.TotalAlloc - before.TotalAlloc; n > 32<<20 {
		t.Errorf("allocated %d MiB to read %d MiB", n>>20, 2*items)
	}
}

// An output that is cut short, or has more after its object, is not a result.
func TestReadStageOfABrokenOutput(t *testing.T) {
	whole := `{"findings":[{"a":1}],"stats":{"passes":1},"summary":{}}`
	for name, in := range map[string]string{
		"cut in the findings": whole[:16],
		"no closing brace":    whole[:len(whole)-1],
		"more after it":       whole + `{}`,
		"a bad finding":       `{"findings":[{"a":}],"stats":{}}`,
		"an array, no object": `[]`,
		"nothing was written": ``,
		"stats that are null": `{"stats":null}`,
	} {
		if _, err := readStage(&Stage{}, strings.NewReader(in)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
