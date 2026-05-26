package graph

// MinimumSpanningTree returns a minimum spanning tree within the given graph.
//
// The MST contains all vertices from the given graph as well as the required
// edges for building the MST. The original graph remains unchanged.
func MinimumSpanningTree[K comparable, T any](g Graph[K, T]) (Graph[K, T], error) {
	_ = "STUB: not implemented"
	return nil, nil

	// MaximumSpanningTree returns a minimum spanning tree within the given graph.
	//
	// The MST contains all vertices from the given graph as well as the required
	// edges for building the MST. The original graph remains unchanged.
}

func MaximumSpanningTree[K comparable, T any](g Graph[K, T]) (Graph[K, T], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func spanningTree[K comparable, T any](g Graph[K, T], maximum bool) (Graph[K, T], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:govet
