package graph

import (
	"errors"
)

var ErrTargetNotReachable = errors.New("target vertex not reachable from source")

// CreatesCycle determines whether adding an edge between the two given vertices
// would introduce a cycle in the graph. CreatesCycle will not create an edge.
//
// A potential edge would create a cycle if the target vertex is also a parent
// of the source vertex. In order to determine this, CreatesCycle runs a DFS.
func CreatesCycle[K comparable, T any](g Graph[K, T], source, target K) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// If the adjacent vertex also is the target vertex, the target is a
// parent of the source vertex. An edge would introduce a cycle.

// ShortestPath computes the shortest path between a source and a target vertex
// under consideration of the edge weights. It returns a slice of hash values of
// the vertices forming that path.
//
// The returned path includes the source and target vertices. If the target is
// not reachable from the source, ErrTargetNotReachable will be returned. Should
// there be multiple shortest paths, and arbitrary one will be returned.
//
// ShortestPath has a time complexity of O(|V|+|E|log(|V|)).
func ShortestPath[K comparable, T any](g Graph[K, T], source, target K) ([]K, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// bestPredecessors stores the cheapest or least-weighted predecessor for
// each vertex. Given an edge AC with weight=4 and an edge BC with weight=2,
// the cheapest predecessor for C is B.

// Setting the weight to 1 is required for unweighted graphs whose
// edge weights are 0. Otherwise, all paths would have a sum of 0
// and a random path would be returned.

// If the current vertex is not present in bestPredecessors, current is
// set to the zero value of K. Without this check, this would lead to an
// endless prepending of zero values to the path. Also, the target would
// not be reachable from one of the preceding vertices.

type sccState[K comparable] struct {
	adjacencyMap map[K]map[K]Edge[K]
	components   [][]K
	stack        *stack[K]
	visited      map[K]struct{}
	lowlink      map[K]int
	index        map[K]int
	time         int
}

// StronglyConnectedComponents detects all strongly connected components within
// the graph and returns the hashes of the vertices shaping these components, so
// each component is represented by a []K.
//
// StronglyConnectedComponents can only run on directed graphs.
func StronglyConnectedComponents[K comparable, T any](g Graph[K, T]) ([][]K, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func findSCC[K comparable](vertexHash K, state *sccState[K]) { _ = "STUB: not implemented"; return }

// If the adjacent vertex already is on the stack, the edge joining
// the current and the adjacent vertex is a back ege. Therefore, the
// lowlink value of the vertex has to be updated to the index of the
// adjacent vertex if it is smaller than the current lowlink value.

// If the lowlink value of the vertex is equal to its DFS value, this is the
// head vertex of a strongly connected component that's shaped by the vertex
// and all vertices on the stack.

// AllPathsBetween computes and returns all paths between two given vertices. A
// path is represented as a slice of vertex hashes. The returned slice contains
// these paths.
//
// AllPathsBetween utilizes a non-recursive, stack-based implementation. It has
// an estimated runtime complexity of O(n^2) where n is the number of vertices.
func AllPathsBetween[K comparable, T any](g Graph[K, T], start, end K) ([][]K, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// The algorithm used relies on stacks instead of recursion. It is described
// here: https://boycgit.github.io/all-paths-between-two-vertex/
