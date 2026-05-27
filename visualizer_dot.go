package gotaskflow

import (
	"io"
)

type dotVizer struct{}

// dotGraph represents a graph in DOT format
type dotGraph struct {
	name       string
	isSubgraph bool
	nodes      map[string]*dotNode
	edges      []*dotEdge
	attributes map[string]string
	subgraphs  []*dotGraph
	indent     string
}

// dotNode represents a node in DOT format
type dotNode struct {
	id         string
	attributes map[string]string
}

// dotEdge represents an edge in DOT format
type dotEdge struct {
	from       *dotNode
	to         *dotNode
	attributes map[string]string
}

func newDotGraph(name string) *dotGraph { _ = "STUB: not implemented"; return nil }

func (g *dotGraph) CreateNode(name string) *dotNode { _ = "STUB: not implemented"; return nil }

func (g *dotGraph) CreateEdge(from, to *dotNode, label string) *dotEdge {
	_ = "STUB: not implemented"
	return nil
}

func (g *dotGraph) SubGraph(name string) *dotGraph { _ = "STUB: not implemented"; return nil }

func (g *dotGraph) String() string { _ = "STUB: not implemented"; return "" }

func (node *dotNode) Format(indent string) string { _ = "STUB: not implemented"; return "" }

func (edge *dotEdge) Format(indent string) string { _ = "STUB: not implemented"; return "" }

func quote(s string) string { _ = "STUB: not implemented"; return "" }

func formatAttributes(attrs map[string]string) string { _ = "STUB: not implemented"; return "" }

// visualizeG recursively visualizes the graph and its subgraphs in DOT format
func (v *dotVizer) visualizeG(g *eGraph, parentGraph *dotGraph) error {
	_ = "STUB: not implemented"
	return nil
}

// Visualize generates raw dag text in dot format and writes to writer
func (v *dotVizer) Visualize(tf *TaskFlow, writer io.Writer) error {
	_ = "STUB: not implemented"
	return nil
}
