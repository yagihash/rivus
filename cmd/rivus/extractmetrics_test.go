package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/taint"
)

func TestExtractMetricsFill(t *testing.T) {
	var m extractMetrics
	var buf bytes.Buffer
	cw := &countWriter{w: &buf}
	cw.Write([]byte("abcde"))
	m.add(30*time.Millisecond, cw.count())
	m.add(10*time.Millisecond, int64(3)+(*countWriter)(nil).count())
	m.addRead(7 * time.Millisecond)
	var st taint.Stats
	m.fill(&st)
	if st.IRBytes != 8 || st.ExtractorMilli != 40 || st.ReadMilli != 7 {
		t.Errorf("%+v", st)
	}
}
