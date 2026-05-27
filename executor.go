package gotaskflow

import (
	"io"
	"sync"

	"github.com/noneback/go-taskflow/utils"
)

// Executor schedule and execute taskflow
type Executor interface {
	Wait()                     // Wait block until all tasks finished
	Profile(w io.Writer) error // Profile write flame graph raw text into w
	Trace(w io.Writer) error   // Trace write Chrome Trace Event data into w
	Run(tf *TaskFlow) Executor // Run start to schedule and execute taskflow
}

type innerExecutorImpl struct {
	concurrency uint
	pool        *utils.Copool
	wq          *utils.Queue[*innerNode]
	wg          *sync.WaitGroup
	profiler    *profiler
	tracer      *tracer
	mu          *sync.Mutex
}

// NewExecutor returns an Executor with the specified concurrency and options.
// concurrency must be > 0. Recommend concurrency > runtime.NumCPU and MUST > num(subflows).
func NewExecutor(concurrency uint, opts ...Option) Executor {
	_ = "STUB: not implemented"
	return *new(Executor)
}

// Run start to schedule and execute taskflow
func (e *innerExecutorImpl) Run(tf *TaskFlow) Executor {
	_ = "STUB: not implemented"
	return *new(Executor)
}

func (e *innerExecutorImpl) invokeGraph(g *eGraph, parentSpan *span) bool {
	_ = "STUB: not implemented"
	return false
}

// tasks can only be executed after sched, and joinCounter incr when sched, so here no need to lock up.

func (e *innerExecutorImpl) sche_successors(node *innerNode) { _ = "STUB: not implemented"; return }

// deps all done or condition node or task has been sched.

// make node repeatable

// record submits the span to active observers.
// ok=true means the node completed without panic; profiler only records successful spans.
func (e *innerExecutorImpl) record(s *span, ok bool) { _ = "STUB: not implemented"; return }

// getDependentNames extracts predecessor task names from a node.
func getDependentNames(node *innerNode) []string { _ = "STUB: not implemented"; return nil }

func (e *innerExecutorImpl) invokeStatic(node *innerNode, parentSpan *span, p *Static) func() {
	_ = "STUB: not implemented"
	return nil
}

func (e *innerExecutorImpl) invokeSubflow(node *innerNode, parentSpan *span, p *Subflow) func() {
	_ = "STUB: not implemented"
	return nil
}

func (e *innerExecutorImpl) invokeCondition(node *innerNode, parentSpan *span, p *Condition) func() {
	_ = "STUB: not implemented"
	return nil
}

// e.sche_successors(node)

// do choice and cancel others

func (e *innerExecutorImpl) invokeNode(node *innerNode, parentSpan *span) {
	_ = "STUB: not implemented"
	return
}

func (e *innerExecutorImpl) pushIntoQueue(node *innerNode) { _ = "STUB: not implemented"; return }

func (e *innerExecutorImpl) schedule(nodes ...*innerNode) { _ = "STUB: not implemented"; return }

// graph already canceled, skip scheduling

func (e *innerExecutorImpl) scheduleGraph(parentg, g *eGraph, parentSpan *span) {
	_ = "STUB: not implemented"
	return
}

// Wait: block until all tasks finished
func (e *innerExecutorImpl) Wait() {
	_ = "STUB: not implemented"

	// Profile write flame graph raw text into w
	return
}

func (e *innerExecutorImpl) Profile(w io.Writer) error { _ = "STUB: not implemented"; return nil }

// Trace write Chrome Trace Event data into w
func (e *innerExecutorImpl) Trace(w io.Writer) error { _ = "STUB: not implemented"; return nil }
