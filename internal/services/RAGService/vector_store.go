package ragservice

import "context"

type VectorStore interface {
	Upsert(
		ctx context.Context,
		id string,
		vector []float32,
		payload map[string]any,
	) error
}
