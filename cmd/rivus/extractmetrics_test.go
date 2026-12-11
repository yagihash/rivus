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
	const hold = 20 * time.Millisecond
	pr, pw := io.Pipe()
	// The writer is held by a channel that the test releases only after the reader has been inside Read for at least hold
	// by the clock (the test yields until then, no sleep), so a counted wait shorter than hold means the wait was not counted.
	started := make(chan struct{})
	release := make(chan struct{})
	go func() {
		<-release
		pw.Write([]byte("x"))
		pw.Close()
	}()
	w := &waitReader{r: &signalReader{r: pr, started: started}}
	done := make(chan error, 1)
	go func() {
		_, err := io.ReadAll(w)
		done <- err
	}()
	<-started
	t0 := time.Now()
	for time.Since(t0) < hold {
		runtime.Gosched()
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if w.waited < hold {
		t.Errorf("waited %v, the writer held the reader for at least %v", w.waited, hold)
	}
}
