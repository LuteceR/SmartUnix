package qdrantstorage

import (
	"context"

	"github.com/pkg/errors"
	"github.com/qdrant/go-client/qdrant"
)

type QdrantStorage struct {
	collection string
}

type QdrantClient struct {
	client *qdrant.Client
}

func initClient(host string, port int) (*qdrant.Client, error) {
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: host,
		Port: port,
	})
	if err != nil {
		return nil, errors.Wrap(err, "Error at creating ")
	}
	return client, nil
}

func (cl *QdrantClient) createCollection(name string) error {
	ctx := context.Background()
	err := cl.client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: name,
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
