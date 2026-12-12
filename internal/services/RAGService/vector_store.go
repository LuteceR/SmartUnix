package ragservice

import "context"

type SearchResult struct {
	Text string
}

type VectorStore interface {
	Upsert(
		ctx context.Context,
		id string,
		vector []float32,
		payload map[string]any,
	) error
	Search(
		ctx context.Context,
		vector []float32,
		limit int,
	) ([]SearchResult, error)
}
