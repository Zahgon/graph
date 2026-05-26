package graph

type directed[K comparable, T any] struct {
	hash   Hash[K, T]
	traits *Traits
	store  Store[K, T]
}

func newDirected[K comparable, T any](hash Hash[K, T], traits *Traits, store Store[K, T]) *directed[K, T] {
	_ = "STUB: not implemented"
	return nil
}

func (d *directed[K, T]) Traits() *Traits { _ = "STUB: not implemented"; return nil }

func (d *directed[K, T]) AddVertex(value T, options ...func(*VertexProperties)) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *directed[K, T]) AddVerticesFrom(g Graph[K, T]) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *directed[K, T]) Vertex(hash K) (T, error) { _ = "STUB: not implemented"; return *new(T), nil }

func (d *directed[K, T]) VertexWithProperties(hash K) (T, VertexProperties, error) {
	_ = "STUB: not implemented"
	return *new(T), *new(VertexProperties), nil
}

func (d *directed[K, T]) RemoveVertex(hash K) error { _ = "STUB: not implemented"; return nil }

func (d *directed[K, T]) AddEdge(sourceHash, targetHash K, options ...func(*EdgeProperties)) error {
	_ = "STUB: not implemented"
	return nil
}

// If the user opted in to preventing cycles, run a cycle check.

func (d *directed[K, T]) AddEdgesFrom(g Graph[K, T]) error { _ = "STUB: not implemented"; return nil }

func (d *directed[K, T]) Edge(sourceHash, targetHash K) (Edge[T], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *directed[K, T]) Edges() ([]Edge[K], error) { _ = "STUB: not implemented"; return nil, nil }

func (d *directed[K, T]) UpdateEdge(source, target K, options ...func(properties *EdgeProperties)) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *directed[K, T]) RemoveEdge(source, target K) error { _ = "STUB: not implemented"; return nil }

func (d *directed[K, T]) AdjacencyMap() (map[K]map[K]Edge[K], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *directed[K, T]) PredecessorMap() (map[K]map[K]Edge[K], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *directed[K, T]) addEdge(sourceHash, targetHash K, edge Edge[K]) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *directed[K, T]) Clone() (Graph[K, T], error) { _ = "STUB: not implemented"; return nil, nil }

func (d *directed[K, T]) Order() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *directed[K, T]) Size() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *directed[K, T]) edgesAreEqual(a, b Edge[T]) bool { _ = "STUB: not implemented"; return false }

func (d *directed[K, T]) createsCycle(source, target K) (bool, error) {
	_ = "STUB: not implemented"
	// If the underlying store implements CreatesCycle, use that fast path.
	return false, nil
}

// Slow path.

// copyEdge returns an argument list suitable for the Graph.AddEdge method. This
// argument list is derived from the given edge, hence the name copyEdge.
//
// The last argument is a custom functional option that sets the edge properties
// to the properties of the original edge.
func copyEdge[K comparable](edge Edge[K]) (K, K, func(properties *EdgeProperties)) {
	_ = "STUB: not implemented"
	return *new(K), *new(K), nil
}
