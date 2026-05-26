package graph

type undirected[K comparable, T any] struct {
	hash   Hash[K, T]
	traits *Traits
	store  Store[K, T]
}

func newUndirected[K comparable, T any](hash Hash[K, T], traits *Traits, store Store[K, T]) *undirected[K, T] {
	_ = "STUB: not implemented"
	return nil
}

func (u *undirected[K, T]) Traits() *Traits { _ = "STUB: not implemented"; return nil }

func (u *undirected[K, T]) AddVertex(value T, options ...func(*VertexProperties)) error {
	_ = "STUB: not implemented"
	return nil
}

func (u *undirected[K, T]) Vertex(hash K) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func (u *undirected[K, T]) VertexWithProperties(hash K) (T, VertexProperties, error) {
	_ = "STUB: not implemented"
	return *new(T), *new(VertexProperties), nil
}

func (u *undirected[K, T]) RemoveVertex(hash K) error { _ = "STUB: not implemented"; return nil }

func (u *undirected[K, T]) AddEdge(sourceHash, targetHash K, options ...func(*EdgeProperties)) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:govet // False positive.

// If the user opted in to preventing cycles, run a cycle check.

func (u *undirected[K, T]) AddEdgesFrom(g Graph[K, T]) error { _ = "STUB: not implemented"; return nil }

func (u *undirected[K, T]) AddVerticesFrom(g Graph[K, T]) error {
	_ = "STUB: not implemented"
	return nil
}

func (u *undirected[K, T]) Edge(sourceHash, targetHash K) (Edge[T], error) {
	_ = "STUB: not implemented"
	// In an undirected graph, since multigraphs aren't supported, the edge AB
	// is the same as BA. Therefore, if source[target] cannot be found, this
	// function also looks for target[source].
	return nil, nil
}

type tuple[K comparable] struct {
	source, target K
}

func (u *undirected[K, T]) Edges() ([]Edge[K], error) { _ = "STUB: not implemented"; return nil, nil }

// An undirected graph creates each edge twice internally: The edge (A,B) is
// stored both as (A,B) and (B,A). The Edges method is supposed to return
// one of these two edges, because from an outside perspective, it only is
// a single edge.
//
// To achieve this, Edges keeps track of already-added edges. For each edge,
// it also checks if the reversed edge has already been added - e.g., for
// an edge (A,B), Edges checks if the edge has been added as (B,A).
//
// These reversed edges are built as a custom tuple type, which is then used
// as a map key for access in O(1) time. It looks scarier than it is.

func (u *undirected[K, T]) UpdateEdge(source, target K, options ...func(properties *EdgeProperties)) error {
	_ = "STUB: not implemented"
	return nil
}

func (u *undirected[K, T]) RemoveEdge(source, target K) error {
	_ = "STUB: not implemented"
	return nil
}

func (u *undirected[K, T]) AdjacencyMap() (map[K]map[K]Edge[K], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *undirected[K, T]) PredecessorMap() (map[K]map[K]Edge[K], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *undirected[K, T]) Clone() (Graph[K, T], error) { _ = "STUB: not implemented"; return nil, nil }

func (u *undirected[K, T]) Order() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (u *undirected[K, T]) Size() (int, error) { _ = "STUB: not implemented"; return 0, nil }

// Divide by 2 since every add edge operation on undirected graph is counted
// twice.

func (u *undirected[K, T]) edgesAreEqual(a, b Edge[T]) bool {
	_ = "STUB: not implemented"
	return false
}

func (u *undirected[K, T]) addEdge(sourceHash, targetHash K, edge Edge[K]) error {
	_ = "STUB: not implemented"
	return nil
}
