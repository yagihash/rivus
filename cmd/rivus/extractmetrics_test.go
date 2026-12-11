package main

import (
	"bytes"
	"io"
	"runtime"
	"sync"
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

func TestExtractMetricsSummary(t *testing.T) {
	m := extractMetrics{irBytes: 1234, extractor: 250 * time.Millisecond, read: 40 * time.Millisecond}
	if got, want := m.summary(), "1234 bytes of IR, extractor 250 ms, rivus read 40 ms"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// signalReader tells that a Read has begun (once) before it blocks on the pipe.
type signalReader struct {
	r       io.Reader
	started chan struct{}
	once    sync.Once
}

func (s *signalReader) Read(p []byte) (int, error) {
	s.once.Do(func() { close(s.started) })
	return s.r.Read(p)
}

// The wait for the writer is not decode time.
func TestWaitReaderCountsTheWait(t *testing.T) {
	pr, pw := io.Pipe()
	// The writer is held by a channel until the reader is inside Read, and the test measures the span it held the reader
	// itself. The counted wait must cover that span whatever the clock does, so no fixed sleep is needed.
	started := make(chan struct{})
	var held time.Duration
	go func() {
		<-started
		t0 := time.Now()
		runtime.Gosched()
		held = time.Since(t0)
		pw.Write([]byte("x"))
		pw.Close()
	}()
	w := &waitReader{r: &signalReader{r: pr, started: started}}
	if _, err := io.ReadAll(w); err != nil {
		t.Fatal(err)
	}
	if w.waited < held {
		t.Errorf("waited %v, the writer held the reader for %v", w.waited, held)
	}
}
