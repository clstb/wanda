// Package graph validation and helper methods.
package graph

import (
	"fmt"
)

// Validate checks if the graph is valid by ensuring:
// - All node IDs are unique
// - All edge IDs are unique
// - All edge source and target references exist in nodes
// - Required fields are not empty
func (g *Graph) Validate() error {
	if g == nil {
		return fmt.Errorf("graph is nil")
	}

	// Check for duplicate node IDs
	nodeIDs := make(map[string]bool)
	for _, node := range g.Nodes {
		if node.ID == "" {
			return fmt.Errorf("node missing required field: id")
		}
		if node.Value == "" {
			return fmt.Errorf("node %s missing required field: value", node.ID)
		}
		if nodeIDs[node.ID] {
			return fmt.Errorf("duplicate node ID: %s", node.ID)
		}
		nodeIDs[node.ID] = true
	}

	// Check for duplicate edge IDs and validate references
	edgeIDs := make(map[string]bool)
	for _, edge := range g.Edges {
		if edge.ID == "" {
			return fmt.Errorf("edge missing required field: id")
		}
		if edge.Source == "" {
			return fmt.Errorf("edge %s missing required field: source", edge.ID)
		}
		if edge.Target == "" {
			return fmt.Errorf("edge %s missing required field: target", edge.ID)
		}
		if edgeIDs[edge.ID] {
			return fmt.Errorf("duplicate edge ID: %s", edge.ID)
		}
		edgeIDs[edge.ID] = true

		// Validate source and target references
		if !nodeIDs[edge.Source] {
			return fmt.Errorf("edge %s references non-existent source node: %s", edge.ID, edge.Source)
		}
		if !nodeIDs[edge.Target] {
			return fmt.Errorf("edge %s references non-existent target node: %s", edge.ID, edge.Target)
		}
	}

	return nil
}

// GetNode returns the node with the given ID, or nil if not found.
func (g *Graph) GetNode(id string) *Node {
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			return &g.Nodes[i]
		}
	}
	return nil
}

// GetEdge returns the edge with the given ID, or nil if not found.
func (g *Graph) GetEdge(id string) *Edge {
	for i := range g.Edges {
		if g.Edges[i].ID == id {
			return &g.Edges[i]
		}
	}
	return nil
}

// GetEdgesForNode returns all edges connected to the given node ID (as source or target).
func (g *Graph) GetEdgesForNode(nodeID string) []Edge {
	var edges []Edge
	for _, edge := range g.Edges {
		if edge.Source == nodeID || edge.Target == nodeID {
			edges = append(edges, edge)
		}
	}
	return edges
}
