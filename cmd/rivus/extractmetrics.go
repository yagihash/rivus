package main

import (
	"io"
	"time"

	"github.com/yagihash/rivus/internal/taint"
)

// extractMetrics is what the extractors of Dart and Rust cost, to be recorded in stats (the scale watch compares it before and after a
// change). The bytes of the stream do not depend on the machine; the times do. A run with no extractor (Go, -ir) has none of it.
type extractMetrics struct {
	irBytes   int64
	extractor time.Duration
	read      time.Duration
}

func (m *extractMetrics) add(d time.Duration, bytes int64) {
	m.extractor += d
	m.irBytes += bytes
}

// addRead is the time of the core to take the stream in. With the IR on disk the core reads while the extractor writes, so
// this overlaps extractor_ms.
func (m *extractMetrics) addRead(d time.Duration) { m.read += d }

func (m *extractMetrics) fill(st *taint.Stats) {
	st.IRBytes = m.irBytes
	st.ExtractorMilli = m.extractor.Milliseconds()
	st.ReadMilli = m.read.Milliseconds()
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
