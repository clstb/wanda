// Package graph provides data structures for representing graph nodes, edges, and graphs.
// This is based on the TypeScript implementation from turutupa/cosmo.
// Reference: https://github.com/turutupa/cosmo/blob/main/src/types.ts
package graph

// Node represents a graph node with an ID, value, and optional position.
// Maps to TNode in the TypeScript implementation.
type Node struct {
	ID       string      `json:"id" yaml:"id"`
	Value    string      `json:"value" yaml:"value"`
	Position *Coordinate `json:"position,omitempty" yaml:"position,omitempty"`
}

// Edge represents a directed edge between two nodes.
// Maps to TEdge in the TypeScript implementation.
type Edge struct {
	ID     string       `json:"id" yaml:"id"`
	Source string       `json:"source" yaml:"source"`
	Target string       `json:"target" yaml:"target"`
	Path   []Coordinate `json:"path,omitempty" yaml:"path,omitempty"`
}

// Coordinate represents a 2D position with x and y coordinates.
// Maps to TCoordinate in the TypeScript implementation.
type Coordinate struct {
	X int `json:"x" yaml:"x"`
	Y int `json:"y" yaml:"y"`
}

// Graph represents a collection of nodes and edges.
// Maps to the graph structure in the TypeScript implementation.
type Graph struct {
	Nodes []Node `json:"nodes" yaml:"nodes"`
	Edges []Edge `json:"edges" yaml:"edges"`
}

// NewGraph creates a new Graph with the given nodes and edges.
func NewGraph(nodes []Node, edges []Edge) *Graph {
	return &Graph{
		Nodes: nodes,
		Edges: edges,
	}
}
