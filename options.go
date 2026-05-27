package gotaskflow

// Option configures executor behavior.
type Option func(*innerExecutorImpl)

// WithProfiler enables flame graph profiling for task execution analysis.
func WithProfiler() Option { _ = "STUB: not implemented"; return *new(Option) }

// WithTracer enables Chrome Trace Event recording for task execution analysis.
// The trace output can be visualized in chrome://tracing or Perfetto UI.
func WithTracer() Option { _ = "STUB: not implemented"; return *new(Option) }
