package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/yagihash/rivus/internal/extractstats"
	"github.com/yagihash/rivus/internal/taint"
)

// extractMetrics is what the extractors of Dart and Rust cost, to be recorded in stats (the scale watch compares it before and after a
// change). The bytes of the stream do not depend on the machine; the times do. A run with no extractor (Go, -ir) has none of
// these three; langs has what each language that was read took, Go too.
type extractMetrics struct {
	irBytes   int64
	extractor time.Duration
	read      time.Duration
	langs     []extractstats.Language
}

func (m *extractMetrics) add(d time.Duration, bytes int64) {
	m.extractor += d
	m.irBytes += bytes
}

// addRead is the time of the core to decode the stream, without the time it waited for the extractor to write. With the IR on
// disk the core reads while the extractor writes, so this can still overlap extractor_ms.
func (m *extractMetrics) addRead(d time.Duration) { m.read += d }

// addStderr takes the line of stats of an extractor from its standard error. An extractor that writes none (one that the
// user gave) is not an error; a line that cannot be read is said, and the analysis goes on without it.
func (m *extractMetrics) addStderr(lang string, stderr []byte) {
	l, err := extractstats.Parse(lang, stderr)
	switch {
	case errors.Is(err, extractstats.ErrNoLine):
	case err != nil:
		fmt.Fprintf(os.Stderr, "rivus: the %s extractor: %s\n", lang, sanitizeForTerminal([]byte(err.Error())))
	default:
		m.langs = append(m.langs, l)
	}
}

func (m *extractMetrics) fill(st *taint.Stats) {
	st.Extract = m.langs
	st.IRBytes = m.irBytes
	st.ExtractorMilli = m.extractor.Milliseconds()
	st.ReadMilli = m.read.Milliseconds()
}

// summary is the line that rivus index and analyze -v print on stderr (index appends its own total).
func (m *extractMetrics) summary() string {
	return fmt.Sprintf("%d bytes of IR, extractor %d ms, rivus read %d ms", m.irBytes, m.extractor.Milliseconds(), m.read.Milliseconds())
}

// waitReader adds up the time spent inside Read, which for a pipe is the time spent waiting for the writer.
type waitReader struct {
	r      io.Reader
	waited time.Duration
}

func (w *waitReader) Read(p []byte) (int, error) {
	t0 := time.Now()
	n, err := w.r.Read(p)
	w.waited += time.Since(t0)
	return n, err
}

// countWriter counts what goes through it. A nil one has counted nothing.
type countWriter struct {
	w io.Writer
	n int64
}

func (c *countWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

func (c *countWriter) count() int64 {
	if c == nil {
		return 0
	}
	return c.n
}
