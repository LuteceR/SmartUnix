package bootstrap

import (
	"github.com/LuteceR/SmartUnix/config"
	ragservice "github.com/LuteceR/SmartUnix/internal/services/RAGService"
)

func InitRAGService(cfg *config.Config, storage ragservice.VectorStore) *ragservice.RAGService {
	return ragservice.NewRagService(cfg, storage)
}
