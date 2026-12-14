package rag_service_api

import (
	"context"

	"github.com/LuteceR/SmartUnix/internal/pb/rag"
	ragservice "github.com/LuteceR/SmartUnix/internal/services/RAGService"
)

type ragService interface {
	Add(
		ctx context.Context,
		id string,
		content string,
		chunkSize int,
		payload ragservice.PayloadBook,
	) error
	Query(ctx context.Context)
}

type RagServiceAPI struct {
	rag.UnimplementedRAGAssistanServiceServer
	ragService    ragService
	vectorStorage ragservice.VectorStore
}

func NewRagServiceAPI(ragServiceAPI ragService) *RagServiceAPI {
	return &RagServiceAPI{
		ragService: ragServiceAPI,
	}
}
