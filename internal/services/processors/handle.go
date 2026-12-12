package processors

import (
	"context"

	"github.com/LuteceR/SmartUnix/internal/pb/models"
)

func (p *RagProcessor) Handle(ctx context.Context, book *models.Book) error {
	return p.ragService.UpsertBook(ctx, []*models.Book{book})
}
