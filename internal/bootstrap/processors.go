package bootstrap

import (
	ragservice "github.com/LuteceR/SmartUnix/internal/services/RAGService"
	"github.com/LuteceR/SmartUnix/internal/services/processors"
)

func InitInfoProcessor(ragService *ragservice.RAGService) *processors.RagProcessor {
	return processors.NewInfoProcessor(ragService)
}
