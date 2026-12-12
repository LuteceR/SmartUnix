package addconsumergo

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/LuteceR/SmartUnix/internal/pb/models"
	"github.com/segmentio/kafka-go"
)

func (c *AddDocumentConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           c.kafkaBroker,
		GroupID:           "StudentService_group",
		Topic:             c.topicName,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
	})
	defer r.Close()

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			slog.Error("BookUpsertConsumer.consume error", "error", err.Error())
		}
		var book *models.Book
		err = json.Unmarshal(msg.Value, &book)
		if err != nil {
			slog.Error("parce", "error", err)
			continue
		}
		err = c.addDocumentProcessor.Handle(ctx, book)
		if err != nil {
			slog.Error("Handle", "error", err)
		}
	}
}
