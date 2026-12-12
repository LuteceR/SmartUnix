package addconsumergo

import (
	"context"

	"github.com/LuteceR/SmartUnix/internal/pb/models"
)

type addDocumentProcessor interface {
	Handle(ctx context.Context, book *models.Book) error
}

type AddDocumentConsumer struct {
	addDocumentProcessor addDocumentProcessor
	kafkaBroker          []string
	topicName            string
}

func NewBookUpsertConsumer(
	addDocumentProcessor addDocumentProcessor,
	kafkaBroker []string,
	topicName string) *AddDocumentConsumer {
	return &AddDocumentConsumer{
		addDocumentProcessor,
		kafkaBroker,
		topicName,
	}
}
