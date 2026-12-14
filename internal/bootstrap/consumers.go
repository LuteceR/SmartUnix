package bootstrap

import (
	"fmt"

	"github.com/LuteceR/SmartUnix/config"
	addconsumergo "github.com/LuteceR/SmartUnix/internal/consumer/add_consumer.go"
	"github.com/LuteceR/SmartUnix/internal/services/processors"
)

func InitUpsertBookConsumer(cfg *config.Config, processor *processors.RagProcessor) *addconsumergo.AddDocumentConsumer {
	kafkaBrockers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return addconsumergo.NewDocumentConsumer(
		processor,
		kafkaBrockers,
		cfg.Kafka.BookUpsertTopicName,
	)
}
