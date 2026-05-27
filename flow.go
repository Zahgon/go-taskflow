package gotaskflow

var builder = flowBuilder{}

type flowBuilder struct{}

// Condition Wrapper
type Condition struct {
	handle func() uint
	mapper map[uint]*innerNode
}

// Static Wrapper
type Static struct {
	handle func()
}

// Subflow Wrapper
type Subflow struct {
	handle func(sf *Subflow)
	g      *eGraph
}

// Push pushs all tasks into subflow
func (sf *Subflow) push(tasks ...*Task) { _ = "STUB: not implemented"; return }

func (tf *flowBuilder) NewStatic(name string, f func()) *innerNode {
	_ = "STUB: not implemented"
	return nil
}

func (fb *flowBuilder) NewSubflow(name string, f func(sf *Subflow)) *innerNode {
	_ = "STUB: not implemented"
	return nil
}

func (fb *flowBuilder) NewCondition(name string, f func() uint) *innerNode {
	_ = "STUB: not implemented"
	return nil
}

// NewStaticTask returns a static task
func (sf *Subflow) NewTask(name string, f func()) *Task { _ = "STUB: not implemented"; return nil }

// NewSubflow returns a subflow task
func (sf *Subflow) NewSubflow(name string, f func(sf *Subflow)) *Task {
	_ = "STUB: not implemented"
	return nil
}

// NewCondition returns a condition task. The predict func return value determines its successor.
func (sf *Subflow) NewCondition(name string, predict func() uint) *Task {
	_ = "STUB: not implemented"
	return nil
}
