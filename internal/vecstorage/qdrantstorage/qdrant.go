package qdrantstorage

import (
	"context"
	"fmt"

	ragservice "github.com/LuteceR/SmartUnix/internal/services/RAGService"
	"github.com/pkg/errors"
	"github.com/qdrant/go-client/qdrant"
)

type QdrantClient struct {
	client     *qdrant.Client
	collection string
}

func InitClient(host string, port int) (*QdrantClient, error) {
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: host,
		Port: port,
	})
	if err != nil {
		return nil, errors.Wrap(err, "Error at creating ")
	}
	return &QdrantClient{
		client,
		"",
	}, nil
}

func (cl *QdrantClient) CreateCollection(collection string, vectorSize uint64) error {
	ctx := context.Background()
	if vectorSize == 0 {
		return fmt.Errorf("vector size must be greater than zero")
	}

	exists, err := cl.client.CollectionExists(ctx, collection)
	if err != nil {
		return errors.Wrap(err, "Error checking collection")
	}
	if exists {
		cl.collection = collection
		return nil
	}

	err = cl.client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: collection,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     vectorSize,
			Distance: qdrant.Distance_Dot,
		}),
	})
	if err != nil {
		return errors.Wrap(err, "Error at creating collection")
	}
	cl.collection = collection
	return nil
}

func (cl *QdrantClient) Search(ctx context.Context, vector []float32, limit int) ([]ragservice.SearchResult, error) {
	if len(vector) == 0 {
		return nil, fmt.Errorf("vector is empty")
	}
	if limit <= 0 {
		return nil, fmt.Errorf("limit must be greater than zero")
	}

	queryLimit := uint64(limit)
	points, err := cl.client.Query(ctx, &qdrant.QueryPoints{
		CollectionName: cl.collection,
		Query:          qdrant.NewQuery(vector...),
		Limit:          &queryLimit,
		WithPayload:    qdrant.NewWithPayload(true),
	})
	if err != nil {
		return nil, errors.Wrap(err, "couldn't search Qdrant collection")
	}

	results := make([]ragservice.SearchResult, 0, len(points))
	for _, point := range points {
		if point == nil {
			continue
		}
		textValue, ok := point.Payload["text"]
		if !ok || textValue == nil {
			continue
		}
		results = append(results, ragservice.SearchResult{
			Text: textValue.GetStringValue(),
		})
	}
	return results, nil
}

func (cl *QdrantClient) Upsert(ctx context.Context, id string, vector []float32, payload map[string]any) error {
	if len(vector) == 0 {
		return fmt.Errorf("vector is empty")
	}
	_, err := cl.client.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: cl.collection,
		Points: []*qdrant.PointStruct{
			{
				Id:      qdrant.NewIDUUID(id),
				Vectors: qdrant.NewVectors(vector...),
				Payload: qdrant.NewValueMap(payload),
			},
		},
	})
	if err != nil {
		return fmt.Errorf("couldn't upsert vector into Qdrant's collection: %w", err)
	}
	return nil
}
