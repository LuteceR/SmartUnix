package qdrantstorage

import (
	"context"
	"fmt"

	"github.com/pkg/errors"
	"github.com/qdrant/go-client/qdrant"
)

type QdrantClient struct {
	client     *qdrant.Client
	collection string
}

func initClient(host string, port int, collection string) (*QdrantClient, error) {
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: host,
		Port: port,
	})
	if err != nil {
		return nil, errors.Wrap(err, "Error at creating ")
	}
	return &QdrantClient{
		client,
		collection,
	}, nil
}

func (cl *QdrantClient) createCollection() error {
	ctx := context.Background()
	err := cl.client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: cl.collection,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     4,
			Distance: qdrant.Distance_Dot,
		}),
	})
	if err != nil {
		return errors.Wrap(err, "Error at creating collection")
	}
	return nil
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
		return fmt.Errorf("couldn't upsert vector into Qdrant's collection")
	}
	return nil
}
