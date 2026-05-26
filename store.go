package graph

import (
	"sync"
)

// Store represents a storage for vertices and edges. The graph library provides an in-memory store
// by default and accepts any Store implementation to work with - for example, an SQL store.
//
// When implementing your own Store, make sure the individual methods and their behavior adhere to
// this documentation. Otherwise, the graphs aren't guaranteed to behave as expected.
type Store[K comparable, T any] interface {
	// AddVertex should add the given vertex with the given hash value and vertex properties to the
	// graph. If the vertex already exists, it is up to you whether ErrVertexAlreadyExists or no
	// error should be returned.
	AddVertex(hash K, value T, properties VertexProperties) error

	// Vertex should return the vertex and vertex properties with the given hash value. If the
	// vertex doesn't exist, ErrVertexNotFound should be returned.
	Vertex(hash K) (T, VertexProperties, error)

	// RemoveVertex should remove the vertex with the given hash value. If the vertex doesn't
	// exist, ErrVertexNotFound should be returned. If the vertex has edges to other vertices,
	// ErrVertexHasEdges should be returned.
	RemoveVertex(hash K) error

	// ListVertices should return all vertices in the graph in a slice.
	ListVertices() ([]K, error)

	// VertexCount should return the number of vertices in the graph. This should be equal to the
	// length of the slice returned by ListVertices.
	VertexCount() (int, error)

	// AddEdge should add an edge between the vertices with the given source and target hashes.
	//
	// If either vertex doesn't exit, ErrVertexNotFound should be returned for the respective
	// vertex. If the edge already exists, ErrEdgeAlreadyExists should be returned.
	AddEdge(sourceHash, targetHash K, edge Edge[K]) error

	// UpdateEdge should update the edge between the given vertices with the data of the given
	// Edge instance. If the edge doesn't exist, ErrEdgeNotFound should be returned.
	UpdateEdge(sourceHash, targetHash K, edge Edge[K]) error

	// RemoveEdge should remove the edge between the vertices with the given source and target
	// hashes.
	//
	// If either vertex doesn't exist, it is up to you whether ErrVertexNotFound or no error should
	// be returned. If the edge doesn't exist, it is up to you whether ErrEdgeNotFound or no error
	// should be returned.
	RemoveEdge(sourceHash, targetHash K) error

	// Edge should return the edge joining the vertices with the given hash values. It should
	// exclusively look for an edge between the source and the target vertex, not vice versa. The
	// graph implementation does this for undirected graphs itself.
	//
	// Note that unlike Graph.Edge, this function is supposed to return an Edge[K], i.e. an edge
	// that only contains the vertex hashes instead of the vertices themselves.
	//
	// If the edge doesn't exist, ErrEdgeNotFound should be returned.
	Edge(sourceHash, targetHash K) (Edge[K], error)

	// ListEdges should return all edges in the graph in a slice.
	ListEdges() ([]Edge[K], error)

	// EdgeCount should return the number of edges in the graph. This should be equal to the
	// length of the slice returned by ListEdges.
	EdgeCount() (int, error)
}

type memoryStore[K comparable, T any] struct {
	lock             sync.RWMutex
	vertices         map[K]T
	vertexProperties map[K]VertexProperties

	// outEdges and inEdges store all outgoing and ingoing edges for all vertices. For O(1) access,
	// these edges themselves are stored in maps whose keys are the hashes of the target vertices.
	outEdges  map[K]map[K]Edge[K] // source -> target
	inEdges   map[K]map[K]Edge[K] // target -> source
	edgeCount int
}

func newMemoryStore[K comparable, T any]() Store[K, T] { _ = "STUB: not implemented"; return nil }

func (s *memoryStore[K, T]) AddVertex(k K, t T, p VertexProperties) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *memoryStore[K, T]) ListVertices() ([]K, error) { _ = "STUB: not implemented"; return nil, nil }

func (s *memoryStore[K, T]) VertexCount() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (s *memoryStore[K, T]) Vertex(k K) (T, VertexProperties, error) {
	_ = "STUB: not implemented"
	return *new(T), *new(VertexProperties), nil
}

func (s *memoryStore[K, T]) RemoveVertex(k K) error { _ = "STUB: not implemented"; return nil }

func (s *memoryStore[K, T]) AddEdge(sourceHash, targetHash K, edge Edge[K]) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *memoryStore[K, T]) UpdateEdge(sourceHash, targetHash K, edge Edge[K]) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *memoryStore[K, T]) RemoveEdge(sourceHash, targetHash K) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *memoryStore[K, T]) Edge(sourceHash, targetHash K) (Edge[K], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *memoryStore[K, T]) EdgeCount() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (s *memoryStore[K, T]) ListEdges() ([]Edge[K], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// CreatesCycle is a fastpath version of [CreatesCycle] that avoids calling
// [PredecessorMap], which generates large amounts of garbage to collect.
//
// Because CreatesCycle doesn't need to modify the PredecessorMap, we can use
// inEdges instead to compute the same thing without creating any copies.
func (s *memoryStore[K, T]) CreatesCycle(source, target K) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// If the adjacent vertex also is the target vertex, the target is a
// parent of the source vertex. An edge would introduce a cycle.
