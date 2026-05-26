package graph

// Union combines two given graphs into a new graph. The vertex hashes in both
// graphs are expected to be unique. The two input graphs will remain unchanged.
//
// Both graphs should be either directed or undirected. All traits for the new
// graph will be derived from g.
func Union[K comparable, T any](g, h Graph[K, T]) (Graph[K, T], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:govet

// If the edge addedEdges[source][target] exists, the edge
// has already been created and thus can be skipped here.

// unionFind implements a union-find or disjoint set data structure that works
// with vertex hashes as vertices. It's an internal helper type at the moment,
// but could perhaps be exposed publicly in the future.
//
// unionFind is not related to the Union function.
type unionFind[K comparable] struct {
	parents map[K]K
}

func newUnionFind[K comparable](vertices ...K) *unionFind[K] { _ = "STUB: not implemented"; return nil }

func (u *unionFind[K]) add(vertex K) { _ = "STUB: not implemented"; return }

func (u *unionFind[K]) union(vertex1, vertex2 K) { _ = "STUB: not implemented"; return }

func (u *unionFind[K]) find(vertex K) K { _ = "STUB: not implemented"; return *new(K) }

// Perform a path compression in order to optimize of future find calls.

func copyVertexProperties(source VertexProperties) func(*VertexProperties) {
	_ = "STUB: not implemented"
	return nil
}
