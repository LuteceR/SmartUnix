package ragservice

import (
	"context"
	"fmt"

	"github.com/LuteceR/SmartUnix/internal/pb/models"
)

func (rag *RAGService) UpsertBook(ctx context.Context, books []*models.Book) error {
	return fmt.Errorf("RAGService.UpsertBook is not implemented")
}
