package bootstrap

import (
	server "github.com/LuteceR/SmartUnix/internal/api/rag_service_api"
	ragservice "github.com/LuteceR/SmartUnix/internal/services/RAGService"
)

func InitRagAPI(ragService *ragservice.RAGService) *server.RagServiceAPI {
	return server.NewRagServiceAPI(ragService)
}
