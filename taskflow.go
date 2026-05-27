package gotaskflow

import (
	"io"
)

// TaskFlow represents a series of tasks
type TaskFlow struct {
	graph  *eGraph
	frozen bool
}

// Reset resets taskflow
func (tf *TaskFlow) Reset() {
	_ = "STUB: not implemented"
	// tf.graph.reset()
	return
}

// NewTaskFlow returns a taskflow struct
func NewTaskFlow(name string) *TaskFlow { _ = "STUB: not implemented"; return nil }

// Push pushs all task into taskflow
func (tf *TaskFlow) push(tasks ...*Task) { _ = "STUB: not implemented"; return }

func (tf *TaskFlow) Name() string { _ = "STUB: not implemented"; return "" }

// NewStaticTask returns a attached static task
func (tf *TaskFlow) NewTask(name string, f func()) *Task { _ = "STUB: not implemented"; return nil }

// NewSubflow returns a attached subflow task
// NOTICE: instantiate will be invoke only once to instantiate itself
func (tf *TaskFlow) NewSubflow(name string, instantiate func(sf *Subflow)) *Task {
	_ = "STUB: not implemented"
	return nil
}

// NewCondition returns a attached condition task. NOTICE: The predict func return value determines its successor.
func (tf *TaskFlow) NewCondition(name string, predict func() uint) *Task {
	_ = "STUB: not implemented"
	return nil
}

// Dump writes graph dot data into writer
func (tf *TaskFlow) Dump(writer io.Writer) error { _ = "STUB: not implemented"; return nil }
