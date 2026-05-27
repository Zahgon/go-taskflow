package gotaskflow

import (
	"sync"
	"sync/atomic"
)

type eGraph struct { // execution graph
	name         string
	nodes        []*innerNode
	joinCounter  atomic.Int32
	entries      []*innerNode
	scheCond     *sync.Cond
	instantiated bool
	canceled     atomic.Bool // only changes when task in graph panic
}

func newGraph(name string) *eGraph { _ = "STUB: not implemented"; return nil }

func (g *eGraph) ref() { _ = "STUB: not implemented"; return }

func (g *eGraph) deref() { _ = "STUB: not implemented"; return }

func (g *eGraph) reset() { _ = "STUB: not implemented"; return }

func (g *eGraph) push(n ...*innerNode) { _ = "STUB: not implemented"; return }

func (g *eGraph) setup() { _ = "STUB: not implemented"; return }

func (g *eGraph) recyclable() bool { _ = "STUB: not implemented"; return false }

// walk visits every node in the graph, recursing into instantiated subflows.
func (g *eGraph) walk(fn func(*innerNode)) { _ = "STUB: not implemented"; return }
