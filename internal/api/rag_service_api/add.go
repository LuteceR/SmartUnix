package rag_service_api

import (
	"context"
	"log"

	"github.com/LuteceR/SmartUnix/internal/pb/rag"
)

func (s *RagServiceAPI) Add(
	ctx context.Context,
	req *rag.AddRequest,
) (*rag.AddResponse, error) {
	log.Printf("Received request for adding a document %s", req.GetMetadata().Title)

	response, err := s.ragService.AddDocument(ctx, req.Data)
	if err != nil {
		return &rag.AddResponse{}, err
	}
	return &rag.AddResponse{
		
	}
}
