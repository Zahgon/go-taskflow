package gotaskflow

import (
	"sync"
	"sync/atomic"
)

const (
	kNodeStateIdle = int32(iota + 1)
	kNodeStateWaiting
	kNodeStateRunning
	kNodeStateFinished
)

type nodeType string

const (
	nodeSubflow   nodeType = "subflow"   // subflow
	nodeStatic    nodeType = "static"    // static
	nodeCondition nodeType = "condition" // static
)

type innerNode struct {
	name        string
	successors  []*innerNode
	dependents  []*innerNode
	Typ         nodeType
	ptr         interface{}
	mu          *sync.Mutex
	state       atomic.Int32
	joinCounter atomic.Int32
	g           *eGraph
	priority    TaskPriority
}

func (n *innerNode) recyclable() bool { _ = "STUB: not implemented"; return false }

func (n *innerNode) ref() { _ = "STUB: not implemented"; return }

func (n *innerNode) deref() { _ = "STUB: not implemented"; return }

func (n *innerNode) setup() { _ = "STUB: not implemented"; return }

func (n *innerNode) drop() {
	_ = "STUB: not implemented"
	// release every deps
	return
}

// precede sets a dependency: V depends on N, N must complete before V.
func (n *innerNode) precede(v *innerNode) { _ = "STUB: not implemented"; return }

// hasCondPredecessor reports whether any predecessor of this node is a condition node.
func (n *innerNode) hasCondPredecessor() bool { _ = "STUB: not implemented"; return false }

func newNode(name string) *innerNode { _ = "STUB: not implemented"; return nil }
