package gotaskflow

import (
	"io"
	"sync"
	"time"
)

type profiler struct {
	spans map[attr]*span

	mu *sync.Mutex
}

func newProfiler() *profiler { _ = "STUB: not implemented"; return nil }

func (t *profiler) AddSpan(s *span) { _ = "STUB: not implemented"; return }

type attr struct {
	typ  nodeType
	name string
}

type span struct {
	extra      attr
	begin      time.Time
	cost       time.Duration
	parent     *span
	dependents []string // names of predecessor tasks
}

func (s *span) String() string { _ = "STUB: not implemented"; return "" }

func (t *profiler) draw(w io.Writer) error {
	_ = "STUB: not implemented"
	// compact spans base on name
	return nil
}
