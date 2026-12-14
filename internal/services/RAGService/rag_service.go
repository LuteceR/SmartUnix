package ragservice

import (
	"context"
	"fmt"
	"log"

	"github.com/LuteceR/SmartUnix/config"
	"github.com/openai/openai-go/v4"
	openaiOption "github.com/openai/openai-go/v4/option"
	"google.golang.org/genai"
)

type LlamaServerConfig struct {
}

type RAGService struct {
	LlamaClient        openai.Client
	EmbeddingClient    *genai.Client
	EmbeddingModel     string
	EmbeddingDimension int32
	Storage            VectorStore
}

func NewRagService(cfg *config.Config, storage VectorStore) *RAGService {
	ctx := context.Background()
	baseUrl := fmt.Sprintf("http://%s:%d/v1",
		cfg.LlamaServer.Host,
		cfg.LlamaServer.Port,
	)
	openaiClient := openai.NewClient(
		openaiOption.WithBaseURL(baseUrl),
	)
	genaiClient, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: cfg.GoogleAPIKey,
	})
	if err != nil {
		log.Panicf("Error at initialization of RAG Service, %v", err)
	}
	return &RAGService{
		LlamaClient:        openaiClient,
		EmbeddingClient:    genaiClient,
		EmbeddingModel:     cfg.EmbeddingModel,
		EmbeddingDimension: int32(cfg.Qdrant.VectorSize),
		Storage:            storage,
	}
}
