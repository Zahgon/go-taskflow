package gotaskflow

// Basic component of Taskflow
type Task struct {
	node *innerNode
}

// Precede: Tasks all depend on *this*.
// In Addition, order of tasks is correspond to predict result, ranging from 0...len(tasks)
func (t *Task) Precede(tasks ...*Task) { _ = "STUB: not implemented"; return }

// Succeed: *this* deps on tasks
func (t *Task) Succeed(tasks ...*Task) { _ = "STUB: not implemented"; return }

func (t *Task) Name() string {
	_ = "STUB: not implemented"

	// Priority sets task's sche priority. Noted that due to goroutine concurrent mode, it can only assure task schedule priority, rather than its execution.
	return ""
}

func (t *Task) Priority(p TaskPriority) *Task { _ = "STUB: not implemented"; return nil }

// Task sche priority
type TaskPriority uint

const (
	HIGH = TaskPriority(iota + 1)
	NORMAL
	LOW
)
