// Package tui implements cosmo-style rendering for graph visualization.
// Based on original TypeScript implementation from: https://github.com/turutupa/cosmo
//
// COSMO RENDERING CONVENTIONS:
// ============================
//
// Node Position:
//   - position.Y refers to the TOP of the VALUE frame (not the ID frame!)
//   - ID frame is rendered IDOffset (2) rows ABOVE the value frame
//   - Total node rendering spans from (position.Y - IDOffset) to (position.Y + FrameHeight)
//
// Node Structure (5 lines total at position):
//
//	Y-2: ┌──────────────┐  (ID frame top)
//	Y-1: │   node-id    │  (ID frame middle)
//	Y+0: ┌──────────────┐  (Value frame top - overwrites ID frame bottom)
//	Y+1: │  node-value  │  (Value frame middle - EDGE CONNECTION POINT)
//	Y+2: └──────────────┘  (Value frame bottom)
//
// Edge Connections:
//   - Edges connect at position.Y + 1 (center line of value frame)
//   - Use orthogonal routing with box-drawing characters (─│┌┐└┘)
//
// Rendering Order:
//  1. Edges first (background layer)
//  2. Nodes second (foreground layer)
//
// Layout Algorithm:
//   - Uses tree-based BFS layout (similar to ELK's mrtree)
//   - Nodes arranged in levels based on graph depth
//   - Horizontal spacing: 18 units, Vertical spacing: 8 units
package tui

import (
	"fmt"
	"strings"

	"github.com/clstb/wanda/pkg/graph"
	"github.com/clstb/wanda/pkg/layout"
	"github.com/clstb/wanda/pkg/tui/theme"
)

// Constants from cosmo implementation (cosmo/src/components/node.tsx)
const (
	DefaultNodeWidth = 16 // Width of node frames (inner content width)
	TotalNodeWidth   = 18 // Total width including borders (DefaultNodeWidth + 2)
	FrameHeight      = 5  // Height of complete node rendering (cosmo uses 5, not 3!)
	IDOffset         = 2  // Vertical offset of ID frame above value frame
	TotalNodeHeight  = 5  // Total rendering height
	MaxTextLength    = 14 // Maximum length before text is truncated
	SliceLength      = 12 // Length to slice text to when truncating
)

// Position represents a 2D coordinate
type Position struct {
	X int
	Y int
}

// CellStyle represents the styling for a cell
type CellStyle int

const (
	StyleNormal CellStyle = iota
	StyleHighlight
	StyleFocused
)

// Cell represents a character with its style
type Cell struct {
	Char  rune
	Style CellStyle
}

// PathPoint represents a point on an edge path with its character
type PathPoint struct {
	Position Position
	Char     rune
}

// NodePositions stores calculated positions for each node
type NodePositions map[string]Position

// calculateNodePositions extracts positions from nodes that were already laid out.
// Layout should happen ONCE when graph is loaded (like Cosmo does), not on every render.
func calculateNodePositions(m Model, g *graph.Graph, termWidth, termHeight int) NodePositions {
	positions := make(NodePositions)

	if g == nil || len(g.Nodes) == 0 {
		return positions
	}

	// Check if positions are already computed
	hasPositions := false
	for _, node := range g.Nodes {
		if node.Position != nil {
			hasPositions = true
			break
		}
	}

	// If no positions, compute them using ELK (first time only)
	if !hasPositions {
		err := layout.LayoutWithOptions(g, m.layoutOptions)
		if err != nil {
			// Fallback to manual layout if ELK fails
			return calculateNodePositionsFallback(g, termWidth, termHeight)
		}
	}

	// Extract positions from graph nodes
	for _, node := range g.Nodes {
		if node.Position != nil {
			positions[node.ID] = Position{
				X: node.Position.X,
				Y: node.Position.Y,
			}
		}
	}

	return positions
}

// calculateNodePositionsFallback is the old manual layout algorithm
// used as a fallback if ELK fails
func calculateNodePositionsFallback(g *graph.Graph, termWidth, _ int) NodePositions {
	positions := make(NodePositions)

	if g == nil || len(g.Nodes) == 0 {
		return positions
	}

	// Build adjacency lists (outgoing edges from each node)
	outgoing := make(map[string][]string)
	incoming := make(map[string]int)

	for _, edge := range g.Edges {
		outgoing[edge.Source] = append(outgoing[edge.Source], edge.Target)
		incoming[edge.Target]++
	}

	// Find roots (nodes with no incoming edges)
	roots := []string{}
	for _, node := range g.Nodes {
		if incoming[node.ID] == 0 {
			roots = append(roots, node.ID)
		}
	}

	// If no roots found (cycle with no entry point), pick first node
	if len(roots) == 0 && len(g.Nodes) > 0 {
		roots = append(roots, g.Nodes[0].ID)
	}

	// Tree layout parameters
	levelHeight := 14 // Vertical spacing between levels
	nodeSpacing := 6  // Match cosmo's "elk.spacing.nodeNode": "6"
	startY := 5

	// Detect back-edges to break cycles using DFS
	// This mimics what ELK's mrtree does internally
	visited := make(map[string]bool)
	inStack := make(map[string]bool)
	backEdges := make(map[string]map[string]bool)

	var detectCycles func(nodeID string)
	detectCycles = func(nodeID string) {
		visited[nodeID] = true
		inStack[nodeID] = true

		for _, target := range outgoing[nodeID] {
			if !visited[target] {
				detectCycles(target)
			} else if inStack[target] {
				// Back edge detected - this creates a cycle
				if backEdges[nodeID] == nil {
					backEdges[nodeID] = make(map[string]bool)
				}
				backEdges[nodeID][target] = true
			}
		}

		inStack[nodeID] = false
	}

	for _, root := range roots {
		if !visited[root] {
			detectCycles(root)
		}
	}

	// Also visit any disconnected components
	for _, node := range g.Nodes {
		if !visited[node.ID] {
			detectCycles(node.ID)
		}
	}

	// Now do BFS for layering, ignoring back-edges
	level := make(map[string]int)
	maxLevel := 0

	for _, root := range roots {
		queue := []struct {
			nodeID string
			lvl    int
		}{{root, 0}}

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			// If already assigned a level, use the minimum level (closest to root)
			if existingLvl, exists := level[current.nodeID]; exists {
				if current.lvl < existingLvl {
					level[current.nodeID] = current.lvl
				}
				continue
			}

			level[current.nodeID] = current.lvl
			if current.lvl > maxLevel {
				maxLevel = current.lvl
			}

			// Add children to queue, skipping back-edges
			for _, childID := range outgoing[current.nodeID] {
				// Skip if this is a back edge
				if backEdges[current.nodeID] != nil && backEdges[current.nodeID][childID] {
					continue
				}
				queue = append(queue, struct {
					nodeID string
					lvl    int
				}{childID, current.lvl + 1})
			}
		}
	}

	// Handle any nodes not reached (isolated nodes or disconnected components)
	// Place them at level 0 if they're roots, otherwise at bottom
	for _, node := range g.Nodes {
		if _, ok := level[node.ID]; !ok {
			// If this node is a root (no incoming edges), place it at level 0
			if incoming[node.ID] == 0 {
				level[node.ID] = 0
			} else {
				// Otherwise it's unreachable, place at bottom
				level[node.ID] = maxLevel + 2
			}
		}
	}

	// Count nodes at each level
	levelCounts := make(map[int]int)
	for _, node := range g.Nodes {
		lvl, ok := level[node.ID]
		if !ok {
			lvl = 0
		}
		levelCounts[lvl]++
	}

	// Calculate positions level by level
	for l := 0; l <= maxLevel; l++ {
		y := startY + l*levelHeight
		count := levelCounts[l]

		// Get nodes at this level
		levelNodes := []string{}
		for _, node := range g.Nodes {
			if lvl, ok := level[node.ID]; ok && lvl == l {
				levelNodes = append(levelNodes, node.ID)
			}
		}

		// Calculate total width: (nodeWidth * count) + (spacing * (count - 1))
		// This matches cosmo's layout where nodes are spaced by 6 pixels
		totalWidth := count*TotalNodeWidth + nodeSpacing*(count-1)

		// Center horizontally
		startX := (termWidth - totalWidth) / 2
		if startX < 10 {
			startX = 10
		}

		// Position nodes horizontally at this level
		// All siblings at the same level share the same Y coordinate (like cosmo)
		for i, nodeID := range levelNodes {
			x := startX + i*(TotalNodeWidth+nodeSpacing)
			positions[nodeID] = Position{X: x, Y: y}
		}
	}

	// Edge paths are already computed by the fallback layout algorithm
	return positions
}

// computeEdgePaths calculates routing paths for all edges with collision avoidance.
// Stores the computed paths in edge.Path (like ELK/Cosmo does).

// computeEdgePathWithAvoidance computes a collision-free path between source and target.
// Returns path as []Coordinate matching Cosmo's edge.path format.
func computeEdgePathWithAvoidance(source, target graph.Coordinate, nodes []graph.Node, positions NodePositions) []graph.Coordinate {
	sx, sy := source.X, source.Y
	tx, ty := target.X, target.Y

	// Helper to check if a path collides with any node
	pathCollides := func(path []graph.Coordinate) bool {
		for _, p := range path {
			// Skip start and end points
			if p.X == sx && p.Y == sy {
				continue
			}
			if p.X == tx && p.Y == ty {
				continue
			}

			for _, node := range nodes {
				pos, ok := positions[node.ID]
				if !ok {
					continue
				}

				minX, minY, maxX, maxY := getNodeBoundingBox(pos)

				if p.X >= minX && p.X < maxX && p.Y >= minY && p.Y < maxY {
					return true
				}
			}
		}
		return false
	}

	// Try simple orthogonal routing first
	simplePath := simpleOrthogonalPath(source, target)
	if !pathCollides(simplePath) {
		return simplePath
	}

	// Try alternative routing (swap H/V order)
	altPath := alternativeOrthogonalPath(source, target)
	if !pathCollides(altPath) {
		return altPath
	}

	// Use wide detour as last resort
	return wideDetourPath(source, target)
}

// simpleOrthogonalPath generates a simple H-V-H or V-H-V path.
// Matches Cosmo's getOrthogonalPathPoints from utils.tsx
func simpleOrthogonalPath(source, target graph.Coordinate) []graph.Coordinate {
	sx, sy := source.X, source.Y
	tx, ty := target.X, target.Y

	var path []graph.Coordinate

	isRight := tx >= sx
	isBelow := ty >= sy

	if isRight && isBelow {
		// H-V-H routing
		midX := sx + (tx-sx)/2

		// Horizontal
		for x := sx; x <= midX; x++ {
			path = append(path, graph.Coordinate{X: x, Y: sy})
		}

		// Vertical
		for y := sy + 1; y <= ty; y++ {
			path = append(path, graph.Coordinate{X: midX, Y: y})
		}

		// Horizontal
		for x := midX + 1; x <= tx; x++ {
			path = append(path, graph.Coordinate{X: x, Y: ty})
		}
	} else if !isRight && isBelow {
		// V-H-V routing
		midY := sy + (ty-sy)/2

		// Vertical
		for y := sy; y <= midY; y++ {
			path = append(path, graph.Coordinate{X: sx, Y: y})
		}

		// Horizontal
		if tx < sx {
			for x := sx - 1; x >= tx; x-- {
				path = append(path, graph.Coordinate{X: x, Y: midY})
			}
		} else {
			for x := sx + 1; x <= tx; x++ {
				path = append(path, graph.Coordinate{X: x, Y: midY})
			}
		}

		// Vertical
		for y := midY + 1; y <= ty; y++ {
			path = append(path, graph.Coordinate{X: tx, Y: y})
		}
	} else {
		// Target above or other cases - V-H-V
		midY := sy + (ty-sy)/2

		// Vertical
		if ty < sy {
			for y := sy; y >= midY; y-- {
				path = append(path, graph.Coordinate{X: sx, Y: y})
			}
		} else {
			for y := sy; y <= midY; y++ {
				path = append(path, graph.Coordinate{X: sx, Y: y})
			}
		}

		// Horizontal
		if tx < sx {
			for x := sx - 1; x >= tx; x-- {
				path = append(path, graph.Coordinate{X: x, Y: midY})
			}
		} else {
			for x := sx + 1; x <= tx; x++ {
				path = append(path, graph.Coordinate{X: x, Y: midY})
			}
		}

		// Vertical
		if ty < midY {
			for y := midY - 1; y >= ty; y-- {
				path = append(path, graph.Coordinate{X: tx, Y: y})
			}
		} else {
			for y := midY + 1; y <= ty; y++ {
				path = append(path, graph.Coordinate{X: tx, Y: y})
			}
		}
	}

	return path
}

// alternativeOrthogonalPath tries V-H-V instead of H-V-H or vice versa
func alternativeOrthogonalPath(source, target graph.Coordinate) []graph.Coordinate {
	sx, sy := source.X, source.Y
	tx, ty := target.X, target.Y

	var path []graph.Coordinate

	isRight := tx >= sx
	isBelow := ty >= sy

	if isRight && isBelow {
		// Try V-H-V instead of H-V-H
		midY := sy + (ty-sy)/2

		// Vertical
		for y := sy; y <= midY; y++ {
			path = append(path, graph.Coordinate{X: sx, Y: y})
		}

		// Horizontal
		for x := sx + 1; x <= tx; x++ {
			path = append(path, graph.Coordinate{X: x, Y: midY})
		}

		// Vertical
		for y := midY + 1; y <= ty; y++ {
			path = append(path, graph.Coordinate{X: tx, Y: y})
		}
	} else {
		// Use simple path for other cases
		return simpleOrthogonalPath(source, target)
	}

	return path
}

// wideDetourPath creates a wide detour around obstacles
func wideDetourPath(source, target graph.Coordinate) []graph.Coordinate {
	sx, sy := source.X, source.Y
	tx, ty := target.X, target.Y

	var path []graph.Coordinate

	// Calculate detour position (go right past source node)
	detourX := sx + TotalNodeWidth + 4

	// Horizontal to detour
	for x := sx; x <= detourX; x++ {
		path = append(path, graph.Coordinate{X: x, Y: sy})
	}

	// Vertical to target Y
	if ty > sy {
		for y := sy + 1; y <= ty; y++ {
			path = append(path, graph.Coordinate{X: detourX, Y: y})
		}
	} else {
		for y := sy - 1; y >= ty; y-- {
			path = append(path, graph.Coordinate{X: detourX, Y: y})
		}
	}

	// Horizontal to target
	if tx < detourX {
		for x := detourX - 1; x >= tx; x-- {
			path = append(path, graph.Coordinate{X: x, Y: ty})
		}
	} else {
		for x := detourX + 1; x <= tx; x++ {
			path = append(path, graph.Coordinate{X: x, Y: ty})
		}
	}

	return path
}

// getOrthogonalPathPoints generates all points along an orthogonal path between source and target.
// The bend is at midway horizontal or vertical position, forming an L→⎾ shape.
// Based on cosmo's utils.tsx implementation.
//
// Added collision avoidance: checks if path would intersect with any node in avoidNodes.
// If collision detected, tries alternative routing.
func getOrthogonalPathPoints(source, target Position, avoidNodes []graph.Node, nodePositions NodePositions, direction layout.Direction) []Position {
	sx, sy := source.X, source.Y
	tx, ty := target.X, target.Y

	// Helper to check collision for a path
	hasCollision := func(path []Position) bool {
		if avoidNodes == nil || nodePositions == nil {
			return false
		}

		for _, p := range path {
			// Skip start and end points (they are attached to nodes)
			if p.X == sx && p.Y == sy {
				continue
			}
			if p.X == tx && p.Y == ty {
				continue
			}

			for _, node := range avoidNodes {
				pos, ok := nodePositions[node.ID]
				if !ok {
					continue
				}

				// Use helper to get node bounding box
				minX, minY, maxX, maxY := getNodeBoundingBox(pos)

				if p.X >= minX && p.X < maxX && p.Y >= minY && p.Y < maxY {
					return true
				}
			}
		}
		return false
	}

	generatePath := func(useAltRoute bool) []Position {
		var points []Position

		isRight := tx >= sx
		isBelow := ty >= sy

		// For horizontal layouts, prefer horizontal-first routing
		// For vertical layouts, prefer vertical-first routing (existing behavior)
		horizontalLayout := direction == layout.DirectionRight || direction == layout.DirectionLeft

		// Special case: straight line (same X or same Y)
		if sx == tx {
			// Vertical straight line
			for y := sy; y != ty; {
				points = append(points, Position{X: sx, Y: y})
				if ty > sy {
					y++
				} else {
					y--
				}
			}
			points = append(points, Position{X: tx, Y: ty})
			return points
		}
		if sy == ty {
			// Horizontal straight line
			for x := sx; x != tx; {
				points = append(points, Position{X: x, Y: sy})
				if tx > sx {
					x++
				} else {
					x--
				}
			}
			points = append(points, Position{X: tx, Y: ty})
			return points
		}

		if isRight && isBelow {
			// Target is bottom-right
			// For horizontal layouts: prefer H-V-H (horizontal-first)
			// For vertical layouts: prefer V-H-V (vertical-first, existing behavior)

			if horizontalLayout && !useAltRoute || !horizontalLayout && useAltRoute {
				// Horizontal-first routing: H-V-H (for horizontal layouts)
				midX := sx + (tx-sx)/2

				// Horizontal to midpoint
				for x := sx; x != midX; {
					points = append(points, Position{X: x, Y: sy})
					if midX > sx {
						x++
					} else {
						x--
					}
				}
				points = append(points, Position{X: midX, Y: sy})

				// Vertical to target Y
				for y := sy; y != ty; {
					points = append(points, Position{X: midX, Y: y})
					if ty > sy {
						y++
					} else {
						y--
					}
				}
				points = append(points, Position{X: midX, Y: ty})

				// Final horizontal to target X
				for x := midX; x != tx; {
					points = append(points, Position{X: x, Y: ty})
					if tx > midX {
						x++
					} else {
						x--
					}
				}
				points = append(points, Position{X: tx, Y: ty})
			} else {
				// Vertical-first routing: V-H-V (for vertical layouts)
				midY := sy + (ty-sy)/2

				// Vertical to midpoint
				for y := sy; y != midY; {
					points = append(points, Position{X: sx, Y: y})
					if midY > sy {
						y++
					} else {
						y--
					}
				}
				points = append(points, Position{X: sx, Y: midY})

				// Horizontal to target X
				for x := sx; x != tx; {
					points = append(points, Position{X: x, Y: midY})
					if tx > sx {
						x++
					} else {
						x--
					}
				}
				points = append(points, Position{X: tx, Y: midY})

				// Vertical to target Y
				for y := midY; y != ty; {
					points = append(points, Position{X: tx, Y: y})
					if ty > midY {
						y++
					} else {
						y--
					}
				}
				points = append(points, Position{X: tx, Y: ty})
			}

		} else if !isRight && isBelow {
			// Target is bottom-left
			if horizontalLayout {
				// Horizontal-first for horizontal layouts
				midX := sx + (tx-sx)/2

				// Horizontal
				for x := sx; x != midX; {
					points = append(points, Position{X: x, Y: sy})
					if midX > sx {
						x++
					} else {
						x--
					}
				}
				points = append(points, Position{X: midX, Y: sy})

				// Vertical
				for y := sy; y != ty; {
					points = append(points, Position{X: midX, Y: y})
					if ty > sy {
						y++
					} else {
						y--
					}
				}
				points = append(points, Position{X: midX, Y: ty})

				// Horizontal to target
				for x := midX; x != tx; {
					points = append(points, Position{X: x, Y: ty})
					if tx > midX {
						x++
					} else {
						x--
					}
				}
				points = append(points, Position{X: tx, Y: ty})
			} else {
				// Vertical-first for vertical layouts
				midY := sy + (ty-sy)/2

				// Vertical segment
				for y := sy; y != midY; {
					points = append(points, Position{X: sx, Y: y})
					if midY > sy {
						y++
					} else {
						y--
					}
				}
				points = append(points, Position{X: sx, Y: midY})

				// Horizontal segment
				for x := sx; x != tx; {
					points = append(points, Position{X: x, Y: midY})
					if tx > sx {
						x++
					} else {
						x--
					}
				}
				points = append(points, Position{X: tx, Y: midY})

				// Vertical segment to target
				for y := midY; y != ty; {
					points = append(points, Position{X: tx, Y: y})
					if ty > midY {
						y++
					} else {
						y--
					}
				}
				points = append(points, Position{X: tx, Y: ty})
			}

		} else {
			// For other cases (target above or to sides)
			if horizontalLayout {
				// Horizontal-first for horizontal layouts
				midX := sx + (tx-sx)/2

				// Horizontal
				for x := sx; x != midX; {
					points = append(points, Position{X: x, Y: sy})
					if midX > sx {
						x++
					} else {
						x--
					}
				}
				points = append(points, Position{X: midX, Y: sy})

				// Vertical
				for y := sy; y != ty; {
					points = append(points, Position{X: midX, Y: y})
					if ty > sy {
						y++
					} else {
						y--
					}
				}
				points = append(points, Position{X: midX, Y: ty})

				// Horizontal to target
				for x := midX; x != tx; {
					points = append(points, Position{X: x, Y: ty})
					if tx > midX {
						x++
					} else {
						x--
					}
				}
				points = append(points, Position{X: tx, Y: ty})
			} else {
				// Vertical-first for vertical layouts
				midY := sy + (ty-sy)/2

				// Vertical segment
				for y := sy; y != midY; {
					points = append(points, Position{X: sx, Y: y})
					if midY > sy {
						y++
					} else {
						y--
					}
				}
				points = append(points, Position{X: sx, Y: midY})

				// Horizontal segment
				for x := sx; x != tx; {
					points = append(points, Position{X: x, Y: midY})
					if tx > sx {
						x++
					} else {
						x--
					}
				}
				points = append(points, Position{X: tx, Y: midY})

				// Vertical segment to target
				for y := midY; y != ty; {
					points = append(points, Position{X: tx, Y: y})
					if ty > midY {
						y++
					} else {
						y--
					}
				}
				points = append(points, Position{X: tx, Y: ty})
			}
		}

		return points
	}

	// Try default path
	path := generatePath(false)

	// If collision, try alternative path
	if avoidNodes != nil && hasCollision(path) {
		altPath := generatePath(true)

		// If alt path also collides, try wider detours
		if hasCollision(altPath) {
			// Try increasingly wide detours until we find one that works
			for detourOffset := TotalNodeWidth + 10; detourOffset < 200; detourOffset += 20 {
				var widePath []Position

				// Determine detour direction based on target position
				detourX := sx + detourOffset
				if tx < sx {
					// Target is to the left, detour left
					detourX = sx - detourOffset
				}

				// V-H-V strategy: vertical away from source, horizontal to detour, vertical to target
				// This avoids going horizontal through the source node

				// 1. Vertical to clear source node (go to midpoint Y first)
				midY := sy + (ty-sy)/2
				if midY > sy {
					for y := sy; y <= midY; y++ {
						widePath = append(widePath, Position{X: sx, Y: y})
					}
				} else {
					for y := sy; y >= midY; y-- {
						widePath = append(widePath, Position{X: sx, Y: y})
					}
				}

				// 2. Horizontal to detour X
				if detourX > sx {
					for x := sx + 1; x <= detourX; x++ {
						widePath = append(widePath, Position{X: x, Y: midY})
					}
				} else {
					for x := sx - 1; x >= detourX; x-- {
						widePath = append(widePath, Position{X: x, Y: midY})
					}
				}

				// 3. Vertical to target Y
				if ty > midY {
					for y := midY + 1; y <= ty; y++ {
						widePath = append(widePath, Position{X: detourX, Y: y})
					}
				} else {
					for y := midY - 1; y >= ty; y-- {
						widePath = append(widePath, Position{X: detourX, Y: y})
					}
				}

				// 4. Horizontal to target X
				if tx > detourX {
					for x := detourX + 1; x <= tx; x++ {
						widePath = append(widePath, Position{X: x, Y: ty})
					}
				} else if tx < detourX {
					for x := detourX - 1; x >= tx; x-- {
						widePath = append(widePath, Position{X: x, Y: ty})
					}
				}

				// Check if this detour path works
				if !hasCollision(widePath) {
					return widePath
				}
			}

			// If all detours fail, just return the alt path (better than nothing)
			return altPath
		}

		return altPath
	}

	return path
}

// charForSegment determines the character to represent a segment of path.
// Based on cosmo's utils.tsx implementation.
func charForSegment(prev, current, next *Position) rune {
	isHorizontal := func(a, b Position) bool {
		return a.Y == b.Y && a.X != b.X
	}
	isVertical := func(a, b Position) bool {
		return a.X == b.X && a.Y != b.Y
	}

	if prev == nil && next != nil {
		// Start point - direction towards next
		if isHorizontal(*current, *next) {
			return '─'
		}
		return '│'
	}

	if prev != nil && next == nil {
		// End point - direction coming from prev
		if isHorizontal(*prev, *current) {
			return '─'
		}
		return '│'
	}

	if prev != nil && next != nil {
		fromHoriz := isHorizontal(*prev, *current)
		toHoriz := isHorizontal(*current, *next)
		fromVert := isVertical(*prev, *current)
		toVert := isVertical(*current, *next)

		// Straight line horizontal or vertical
		if fromHoriz && toHoriz {
			return '─'
		}
		if fromVert && toVert {
			return '│'
		}

		// Four corner cases
		// From vertical to horizontal
		if fromVert && toHoriz {
			if prev.Y < current.Y && current.X < next.X {
				return '└' // Coming from above, going right
			}
			if prev.Y < current.Y && current.X > next.X {
				return '┘' // Coming from above, going left
			}
			if prev.Y > current.Y && current.X < next.X {
				return '┌' // Coming from below, going right
			}
			if prev.Y > current.Y && current.X > next.X {
				return '┐' // Coming from below, going left
			}
		}

		// From horizontal to vertical
		if fromHoriz && toVert {
			if prev.X > current.X && current.Y < next.Y {
				return '┌' // Coming from left, going down
			}
			if prev.X < current.X && current.Y < next.Y {
				return '┐' // Coming from right, going down
			}
			if prev.X > current.X && current.Y > next.Y {
				return '└' // Coming from left, going up
			}
			if prev.X < current.X && current.Y > next.Y {
				return '┘' // Coming from right, going up
			}
		}

		// Check for stationary point (same position as prev or next)
		if current.X == prev.X && current.Y == prev.Y {
			// Duplicate point, skip character determination
			return ' '
		}
		if current.X == next.X && current.Y == next.Y {
			// Duplicate point, skip character determination
			return ' '
		}
	}

	// Fallback - this indicates a problem with path generation
	return '·'
}

// makePathRendering converts a path of coordinates into a rendered path with characters.
// Based on cosmo's utils.tsx implementation.
func makePathRendering(path []Position) []PathPoint {
	result := []PathPoint{}

	for i := 0; i < len(path); i++ {
		var prev *Position
		if i > 0 {
			prev = &path[i-1]
		}

		current := path[i]

		// Skip duplicate consecutive points (matching cosmo logic)
		if prev != nil && current.X == prev.X && current.Y == prev.Y {
			// Use path[i-2] as prev if it exists
			if i >= 2 {
				prev = &path[i-2]
			} else {
				prev = nil
			}
		}

		var next *Position
		if i < len(path)-1 {
			next = &path[i+1]
		}

		// Skip duplicate points entirely
		if prev != nil && current.X == prev.X && current.Y == prev.Y {
			continue
		}
		if next != nil && current.X == next.X && current.Y == next.Y {
			continue
		}

		char := charForSegment(prev, &current, next)

		// Only add non-space characters
		if char != ' ' {
			result = append(result, PathPoint{
				Position: current,
				Char:     char,
			})
		}
	}

	return result
}

// renderNode renders a single node with two frames: ID above, value below.
// Returns an array of strings, one per line of the combined rendering.
// Based on cosmo's node.tsx implementation.
//
// In cosmo, the node position refers to the top of the VALUE frame.
// The ID frame is rendered IDOffset rows ABOVE the value frame.
// This function returns lines that should be rendered starting at (position - IDOffset).
//
// Line layout (5 lines total):
//
//	Line 0: ID frame top    (at position - 2)
//	Line 1: ID frame middle (at position - 1)
//	Line 2: Value frame top (at position) - overlaps with ID frame bottom
//	Line 3: Value frame middle (at position + 1)
//	Line 4: Value frame bottom (at position + 2)
func renderNode(node graph.Node, _, _ bool) []string {
	// Prepare text
	trimmedID := strings.TrimSpace(node.ID)
	trimmedValue := strings.TrimSpace(node.Value)

	var idText, valueText string
	if len(trimmedID) >= MaxTextLength {
		idText = trimmedID[:SliceLength] + ".."
	} else {
		idText = trimmedID
	}

	if len(trimmedValue) >= MaxTextLength {
		valueText = trimmedValue[:SliceLength] + ".."
	} else {
		valueText = trimmedValue
	}

	// Build frames
	// In cosmo, Frame with width=16 creates a frame with 16 INNER width + 2 borders = 18 total
	// So we need to add 2 to match
	innerWidth := DefaultNodeWidth // 16 inner width for content
	horizontal := strings.Repeat("─", innerWidth)

	// ID frame (3 lines)
	idFrame := []string{
		"┌" + horizontal + "┐",
		"│" + centerText(idText, innerWidth) + "│",
		"└" + horizontal + "┘",
	}

	// Value frame (3 lines)
	valueFrame := []string{
		"┌" + horizontal + "┐",
		"│" + centerText(valueText, innerWidth) + "│",
		"└" + horizontal + "┘",
	}

	// Combine frames with overlap:
	// ID frame at lines 0-2, Value frame at lines 2-4
	// They overlap at line 2, where value frame's top border overwrites ID frame's bottom border
	result := make([]string, TotalNodeHeight)
	result[0] = idFrame[0]
	result[1] = idFrame[1]
	result[2] = valueFrame[0] // Value frame top overwrites ID frame bottom
	result[3] = valueFrame[1]
	result[4] = valueFrame[2]

	return result
}

// centerText centers text within given width
func centerText(text string, width int) string {
	if len(text) >= width {
		return text[:width]
	}

	padding := width - len(text)
	leftPad := padding / 2
	rightPad := padding - leftPad

	return strings.Repeat(" ", leftPad) + text + strings.Repeat(" ", rightPad)
}

// Helper function to get node's bounding box
func getNodeBoundingBox(pos Position) (x1, y1, x2, y2 int) {
	// Node frame starts at Y - IDOffset (ID frame top)
	// Total height includes ID frame (IDOffset) + value frame (FrameHeight)
	// Width is TotalNodeWidth
	return pos.X, pos.Y - IDOffset, pos.X + TotalNodeWidth, pos.Y + FrameHeight - IDOffset
}

// drawEdge draws an edge with orthogonal routing using box-drawing characters.
// Based on cosmo's edge.tsx implementation.
func drawEdge(canvas [][]Cell, _ graph.Edge, sourcePos, targetPos Position, _ *theme.Styles, isHighlighted bool, avoidNodes []graph.Node, nodePositions NodePositions, direction layout.Direction) {
	// Calculate edge connection points based on layout direction
	var sourceEdgePos, targetEdgePos Position

	switch direction {
	case layout.DirectionRight, layout.DirectionLeft:
		// Horizontal layouts: edges connect at the sides of nodes
		// Connect at the middle height (Y + 1 is the center of value frame)
		if direction == layout.DirectionRight {
			// Left-to-right: source exits from right side, target enters from left side
			sourceEdgePos = Position{
				X: sourcePos.X + TotalNodeWidth, // one position after right border
				Y: sourcePos.Y + 1,              // center of value frame
			}
			targetEdgePos = Position{
				X: targetPos.X - 1, // one position before left border
				Y: targetPos.Y + 1,
			}
		} else {
			// Right-to-left: source exits from left side, target enters from right side
			sourceEdgePos = Position{
				X: sourcePos.X - 1, // one position before left border
				Y: sourcePos.Y + 1,
			}
			targetEdgePos = Position{
				X: targetPos.X + TotalNodeWidth, // one position after right border
				Y: targetPos.Y + 1,
			}
		}
	default:
		// Vertical layouts (DirectionDown, DirectionUp): edges connect at top/bottom
		// Connect at the center horizontally (X + TotalNodeWidth/2)
		if direction == layout.DirectionUp {
			// Bottom-to-top: source exits from top, target enters from bottom
			sourceEdgePos = Position{
				X: sourcePos.X + TotalNodeWidth/2,
				Y: sourcePos.Y - IDOffset - 1, // one position above ID frame top
			}
			targetEdgePos = Position{
				X: targetPos.X + TotalNodeWidth/2,
				Y: targetPos.Y + FrameHeight - IDOffset, // one position below value frame bottom
			}
		} else {
			// Top-to-bottom (DirectionDown): source exits from bottom, target enters from top
			sourceEdgePos = Position{
				X: sourcePos.X + TotalNodeWidth/2,
				Y: sourcePos.Y + FrameHeight - IDOffset, // one position below value frame bottom (Y+2+1=Y+3)
			}
			targetEdgePos = Position{
				X: targetPos.X + TotalNodeWidth/2,
				Y: targetPos.Y - IDOffset - 1, // one position above ID frame top (Y-2-1=Y-3)
			}
		}
	}

	// Calculate path points with simple orthogonal routing
	path := getOrthogonalPathPoints(sourceEdgePos, targetEdgePos, avoidNodes, nodePositions, direction)

	// Convert to rendering with characters
	renderedPath := makePathRendering(path)

	// Determine style
	style := StyleNormal
	if isHighlighted {
		style = StyleHighlight
	}

	// Draw each point in path
	for _, point := range renderedPath {
		x := point.Position.X
		y := point.Position.Y

		// Check bounds
		if x >= 0 && x < len(canvas[0]) && y >= 0 && y < len(canvas) {
			existingCell := canvas[y][x]

			// Don't overwrite nodes (focused nodes or node border characters)
			if existingCell.Style == StyleFocused {
				continue
			}

			// For highlighted edges, we can overwrite normal edges
			// For normal edges, only draw on empty cells or other edges
			if !isHighlighted && existingCell.Char != ' ' && existingCell.Style != StyleNormal {
				continue
			}

			var char rune
			// Apply highlighting to all edge characters
			if isHighlighted {
				switch point.Char {
				case '─':
					char = '━'
				case '│':
					char = '┃'
				case '└':
					char = '┗'
				case '┘':
					char = '┛'
				case '┌':
					char = '┏'
				case '┐':
					char = '┓'
				default:
					char = point.Char
				}
			} else {
				char = point.Char
			}

			// No directional arrows - keep clean box-drawing characters

			canvas[y][x] = Cell{Char: char, Style: style}
		}
	}
}

// renderGraph renders the entire graph using cosmo-style rendering.
func (m Model) renderGraph() string {
	if m.graph == nil {
		return "No graph loaded"
	}

	positions := calculateNodePositions(m, m.graph, m.termWidth, m.termHeight)

	// Create a 2D canvas for rendering with styling
	canvas := make([][]Cell, m.termHeight)
	for i := range canvas {
		canvas[i] = make([]Cell, m.termWidth)
		for j := range canvas[i] {
			canvas[i][j] = Cell{Char: ' ', Style: StyleNormal}
		}
	}

	// Apply pan offset to positions (viewport panning)
	// Convert from graph coordinates to screen coordinates
	// Screen = Graph - ViewportOffset (like Cosmo: position.x - cursor.x)
	adjustedPositions := make(NodePositions)
	for id, pos := range positions {
		adjustedPositions[id] = Position{
			X: pos.X - m.offsetX,
			Y: pos.Y - m.offsetY,
		}
	}

	// FIRST PASS: Render all normal edges (non-highlighted)
	for _, edge := range m.graph.Edges {
		// Skip highlighted edges for now
		isHighlighted := m.selectedNodeID == edge.Source || m.selectedNodeID == edge.Target
		if isHighlighted {
			continue
		}

		sourcePos, sourceOk := adjustedPositions[edge.Source]
		targetPos, targetOk := adjustedPositions[edge.Target]

		if !sourceOk || !targetOk {
			continue
		}

		// Draw normal edge with collision avoidance
		// Build list of nodes to avoid (all nodes except source and target)
		var avoidNodes []graph.Node
		for _, node := range m.graph.Nodes {
			if node.ID != edge.Source && node.ID != edge.Target {
				avoidNodes = append(avoidNodes, node)
			}
		}
		drawEdge(canvas, edge, sourcePos, targetPos, m.styles, false, avoidNodes, adjustedPositions, m.layoutOptions.Direction)
	}

	// SECOND PASS: Render highlighted edges (they go ON TOP of normal edges)
	for _, edge := range m.graph.Edges {
		// Only draw highlighted edges
		isHighlighted := m.selectedNodeID == edge.Source || m.selectedNodeID == edge.Target
		if !isHighlighted {
			continue
		}

		sourcePos, sourceOk := adjustedPositions[edge.Source]
		targetPos, targetOk := adjustedPositions[edge.Target]

		if !sourceOk || !targetOk {
			continue
		}

		// Draw highlighted edge with collision avoidance
		// Build list of nodes to avoid (all nodes except source and target)
		var avoidNodes []graph.Node
		for _, node := range m.graph.Nodes {
			if node.ID != edge.Source && node.ID != edge.Target {
				avoidNodes = append(avoidNodes, node)
			}
		}
		drawEdge(canvas, edge, sourcePos, targetPos, m.styles, true, avoidNodes, adjustedPositions, m.layoutOptions.Direction)
	}

	// THIRD PASS: Render nodes (they go ON TOP of edges)
	for _, node := range m.graph.Nodes {
		pos, ok := adjustedPositions[node.ID]
		if !ok {
			continue
		}

		// Check if node is visible (within viewport)
		// In cosmo: position = top of VALUE frame
		// ID frame is rendered at position - IDOffset
		// Total rendering spans from (position - IDOffset) to (position + FrameHeight)
		nodeStartY := pos.Y - IDOffset
		nodeEndY := pos.Y + FrameHeight
		if pos.X+TotalNodeWidth < 0 || pos.X >= m.termWidth ||
			nodeEndY < 0 || nodeStartY >= m.termHeight {
			continue
		}

		isFocused := m.selectedNodeID == node.ID
		isSearchMatch := m.searchQuery != "" &&
			(strings.Contains(strings.ToLower(node.ID), strings.ToLower(m.searchQuery)) ||
				strings.Contains(strings.ToLower(node.Value), strings.ToLower(m.searchQuery)))

		// Check if this node is connected to the selected node
		isConnected := false
		if m.selectedNodeID != "" && !isFocused {
			for _, edge := range m.graph.Edges {
				if (edge.Source == m.selectedNodeID && edge.Target == node.ID) ||
					(edge.Target == m.selectedNodeID && edge.Source == node.ID) {
					isConnected = true
					break
				}
			}
		}

		// Determine node style
		nodeStyle := StyleNormal
		if isFocused {
			nodeStyle = StyleFocused
		} else if isConnected {
			nodeStyle = StyleHighlight // Highlight connected nodes
		} else if isSearchMatch {
			nodeStyle = StyleHighlight
		}

		// Render node (returns array of frame lines)
		lines := renderNode(node, isFocused, isSearchMatch)

		// Place each line of the node on canvas
		// In cosmo: position = top of VALUE frame
		// ID frame starts at position - IDOffset, so rendering starts there
		for lineIdx, line := range lines {
			y := pos.Y - IDOffset + lineIdx

			// Skip if out of bounds
			if y < 0 || y >= m.termHeight {
				continue
			}

			// Place characters on canvas with styling
			x := pos.X
			for _, ch := range line {
				if x >= 0 && x < m.termWidth {
					canvas[y][x] = Cell{Char: ch, Style: nodeStyle}
				}
				x++
			}
		}
	}

	// Convert canvas to string with styling
	var builder strings.Builder

	// ANSI color codes - using cyan for highlights, yellow for focused
	const (
		reset      = "\033[0m"
		cyan       = "\033[96m" // Bright cyan for highlights
		yellow     = "\033[93m" // Bright yellow for focused nodes
		bold       = "\033[1m"
		cyanBold   = "\033[1;96m" // Bold bright cyan
		yellowBold = "\033[1;93m" // Bold bright yellow
	)

	for _, row := range canvas {
		currentStyle := StyleNormal
		for _, cell := range row {
			// Apply style change if needed
			if cell.Style != currentStyle {
				switch cell.Style {
				case StyleHighlight:
					builder.WriteString(cyanBold)
				case StyleFocused:
					builder.WriteString(yellowBold)
				case StyleNormal:
					builder.WriteString(reset)
				}
				currentStyle = cell.Style
			}
			builder.WriteRune(cell.Char)
		}
		// Reset at end of line
		if currentStyle != StyleNormal {
			builder.WriteString(reset)
		}
		builder.WriteRune('\n')
	}

	return builder.String()
}

// renderStatusLine renders the status line at the bottom.
func (m Model) renderStatusLine() string {
	if m.graph == nil {
		return m.styles.StatusLine.Render("No graph loaded")
	}

	status := fmt.Sprintf(
		" Nodes: %d | Edges: %d | Theme: %s | Press ? for help",
		len(m.graph.Nodes),
		len(m.graph.Edges),
		m.theme.Name,
	)

	return m.styles.StatusLine.
		Width(m.termWidth).
		Render(status)
}

// stripANSI removes ANSI escape codes from a string.
func stripANSI(s string) string {
	var result strings.Builder
	inEscape := false

	for i := 0; i < len(s); i++ {
		if s[i] == '\x1b' {
			inEscape = true
			continue
		}
		if inEscape {
			if (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') {
				inEscape = false
			}
			continue
		}
		result.WriteByte(s[i])
	}

	return result.String()
}
