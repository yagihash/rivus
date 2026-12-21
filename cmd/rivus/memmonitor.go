package main

import (
	"math"
	"runtime/metrics"
	"sync"
	"time"
)

// What the run did with its memory limit (the end-of-run report): the most memory that the Go runtime counted in use during
// the run, and the share of the CPU time that went to the collector. Both are only read: nothing here changes what the analysis does
// or finds.

const (
	metricMemTotal    = "/memory/classes/total:bytes"
	metricMemReleased = "/memory/classes/heap/released:bytes"
	metricGCCPU       = "/cpu/classes/gc/total:cpu-seconds"
	metricTotalCPU    = "/cpu/classes/total:cpu-seconds"
	// the heap that the last collection marked as live (Go 1.21 and later); 0 until the first collection has finished
	metricLiveHeap = "/gc/heap/live:bytes"

	memSampleEvery = 250 * time.Millisecond
)

// memMonitor reads runtime/metrics (not runtime.ReadMemStats, which stops the world) while the analysis runs.
type memMonitor struct {
	// rmu guards samples: the goroutine of the monitor, snapshot (the phase lines) and start/stop all read through it
	rmu     sync.Mutex
	samples []metrics.Sample
	gc0     float64
	cpu0    float64

	mu   sync.Mutex
	peak int64
	live int64
	// since is the most in use since the last takePhasePeak (the peak of one phase)
	since int64

	gc, cpu float64

	quit chan struct{}
	done chan struct{}
	once sync.Once

	// stop is -stop-memory (nil: none): each sample is also looked at against it
	stopAt *memoryStop
}

// memReport is what the monitor says at the end of the run.
type memReport struct {
	// PeakBytes is the most that the runtime counted in use: total memory minus what it gave back, the amount that
	// debug.SetMemoryLimit looks at.
	PeakBytes int64
	// GCCPUFraction is the share of the CPU time of the run (from the start of the monitor) that the collector used, in [0, 1].
	GCCPUFraction float64
	// LiveHeapMaxBytes is the largest value of /gc/heap/live:bytes that was read: what the collector marked
	// live. It counts what was allocated while it was marking, so in a phase that allocates fast it can be larger than what is
	// really live (an upper-side guide). It being below the limit is not a necessary condition for keeping the limit (see
	// memory_limit_exceeded and gc_cpu_fraction).
	LiveHeapMaxBytes int64
}

func startMemMonitor(stop *memoryStop) *memMonitor {
	m := &memMonitor{
		stopAt:  stop,
		samples: []metrics.Sample{{Name: metricMemTotal}, {Name: metricMemReleased}, {Name: metricGCCPU}, {Name: metricTotalCPU}, {Name: metricLiveHeap}},
		quit:    make(chan struct{}),
		done:    make(chan struct{}),
	}
	_, m.gc0, m.cpu0, _ = m.read()
	m.sample()
	go func() {
		defer close(m.done)
		t := time.NewTicker(memSampleEvery)
		defer t.Stop()
		for {
			select {
			case <-m.quit:
				return
			case <-t.C:
				m.sample()
			}
		}
	}()
	return m
}

// read gives the memory in use, the CPU seconds of the collector and in all, and the live heap of the last collection. It may be
// called from several goroutines: the samples are read and used under rmu.
func (m *memMonitor) read() (inUse int64, gcCPU, totalCPU float64, live int64) {
	m.rmu.Lock()
	defer m.rmu.Unlock()
	metrics.Read(m.samples)
	u := func(s metrics.Sample) uint64 {
		if s.Value.Kind() == metrics.KindUint64 {
			return s.Value.Uint64()
		}
		return 0
	}
	f := func(s metrics.Sample) float64 {
		if s.Value.Kind() == metrics.KindFloat64 {
			return s.Value.Float64()
		}
		return 0
	}
	total, released := u(m.samples[0]), u(m.samples[1])
	if released > total {
		released = total
	}
	return int64(total - released), f(m.samples[2]), f(m.samples[3]), int64(u(m.samples[4]))
}

func (m *memMonitor) sample() {
	n, _, _, live := m.read()
	m.mu.Lock()
	if live > m.live {
		m.live = live
	}
	if n > m.peak {
		m.peak = n
	}
	if n > m.since {
		m.since = n
	}
	m.mu.Unlock()
	m.stopAt.check(n)
}

// stop ends the goroutine (it leaves none) and gives the report. It may be called more than once.
func (m *memMonitor) stop() memReport {
	m.once.Do(func() {
		close(m.quit)
		<-m.done
		m.sample()
		_, gc, cpu, _ := m.read()
		m.gc, m.cpu = gc-m.gc0, cpu-m.cpu0
	})
	m.mu.Lock()
	defer m.mu.Unlock()
	r := memReport{PeakBytes: m.peak, LiveHeapMaxBytes: m.live}
	if m.cpu > 0 {
		r.GCCPUFraction = math.Round(math.Min(math.Max(m.gc/m.cpu, 0), 1)*1000) / 1000
	}
	return r
}

// snapshot gives the report so far, without ending the monitor (the share is of the CPU time since the start).
func (m *memMonitor) snapshot() memReport {
	m.sample()
	_, gc, cpu, _ := m.read()
	m.mu.Lock()
	defer m.mu.Unlock()
	r := memReport{PeakBytes: m.peak, LiveHeapMaxBytes: m.live}
	if c := cpu - m.cpu0; c > 0 {
		r.GCCPUFraction = math.Round(math.Min(math.Max((gc-m.gc0)/c, 0), 1)*1000) / 1000
	}
	return r
}

// exceedTolerance is how far above the limit the peak has to be before the limit counts as exceeded: 5%. The limit is soft, and when
// what the analysis holds live is lower than the limit, the peak stays close to the limit, a little under or over it (0.5% under, in a
// run of a large target with the default limit); only a limit that is lower than the live memory gives a clearly higher peak (1.47
// times, with a limit that is two thirds of it). A line at the limit itself would give true to a run that is fine, by the jitter of
// the samples.
const exceedTolerance = 0.05

// memoryExceeded says whether the peak is more than 5% above the limit. limit 0 is no limit: never.
func memoryExceeded(peak, limit int64) bool {
	return limit > 0 && float64(peak) > float64(limit)*(1+exceedTolerance)
}

// takePhasePeak gives the most memory in use since the last call (or the start), and starts the next phase from what is in use now.
// The peak is of the samples (every 250 ms, and one here), so a phase shorter than that is seen at its ends only.
func (m *memMonitor) takePhasePeak() int64 {
	m.sample()
	n, _, _, _ := m.read()
	m.mu.Lock()
	defer m.mu.Unlock()
	p := m.since
	m.since = n
	return p
}
