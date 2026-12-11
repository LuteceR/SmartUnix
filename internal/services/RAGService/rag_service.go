package ragservice

import (
	"context"
	"fmt"
	"log"

	"github.com/LuteceR/SmartUnix/config"
	"github.com/google/generative-ai-go/genai"
	"github.com/openai/openai-go/v4"
	openaiOption "github.com/openai/openai-go/v4/option"
	googleOption "google.golang.org/api/option"
)

type LlamaServerConfig struct {
}

type RAGService struct {
	LlamaClient    openai.Client
	embeddingModel *genai.EmbeddingModel
	Storage        VectorStore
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
	genaiClient, err := genai.NewClient(ctx, googleOption.WithAPIKey(cfg.GoogleAPIKey))
	if err != nil {
		log.Panic("Error at initialization of RAG Service, %v", err)
		panic(err)
	}
	embModel := genaiClient.EmbeddingModel(cfg.EmbeddingModel)
	return &RAGService{
		openaiClient,
		embModel,
		storage,
	}
}
