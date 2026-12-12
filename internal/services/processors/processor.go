package processors

import (
	"context"

	"github.com/LuteceR/SmartUnix/internal/pb/models"
)

type ragService interface {
	UpsertBook(ctx context.Context, books []*models.Book) error
}

type RagProcessor struct {
	ragService ragService
}

func NewInfoProcessor(ragService ragService) *RagProcessor {
	return &RagProcessor{
		ragService: ragService,
	}
}
