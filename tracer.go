package gotaskflow

import (
	"io"
	"sync"
	"sync/atomic"
	"time"
)

// tracer records task execution events and exports them in Chrome Trace Event Format.
// The output can be visualized in Chrome's chrome://tracing or Perfetto UI (https://ui.perfetto.dev).
type tracer struct {
	events []chromeTraceEvent
	mu     sync.Mutex
	start  time.Time
	tidGen atomic.Int64
}

// chromeTraceEvent represents a single trace event following Chrome Trace Event Format.
type chromeTraceEvent struct {
	Name string            `json:"name"`
	Cat  string            `json:"cat"`
	Ph   string            `json:"ph"`
	Ts   int64             `json:"ts"`
	Dur  int64             `json:"dur"`
	Pid  int               `json:"pid"`
	Tid  int64             `json:"tid"`
	Args map[string]string `json:"args,omitempty"`
}

func newTracer() *tracer { _ = "STUB: not implemented"; return nil }

// AddEvent records a task execution event from the given span.
func (t *tracer) AddEvent(s *span) { _ = "STUB: not implemented"; return }

// Build args with optional parent and dependents

// Store as comma-separated string for simplicity

func (t *tracer) draw(w io.Writer) error { _ = "STUB: not implemented"; return nil }

// traceRecord is an immutable snapshot of task execution events produced by a tracer.
// It represents the observed execution result of a TaskFlow run.
type traceRecord []chromeTraceEvent

// snapshot returns an immutable copy of all recorded trace events.
func (t *tracer) snapshot() traceRecord { _ = "STUB: not implemented"; return *new(traceRecord) }
