package main

import (
	"fmt"


	"github.com/joho/godotenv"
	"github.com/LuteceR/SmartUnix/config"
	"github.com/LuteceR/SmartUnix/internal/bootstrap"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		panic(fmt.Sprintf("error at reading env file, %v", err))
	}

	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		panic(fmt.Sprintf("Error at reading config file, %v", err))
	}

	vectorStore := bootstrap.InitVectorStorage(cfg, cfg.Qdrant.Host, cfg.Qdrant.PortgRPC, cfg.Qdrant.Collection)
	ragService := bootstrap.InitRAGService(cfg, vectorStore)
	ragProcessor := bootstrap.InitInfoProcessor(ragService)
	addConsumer := bootstrap.InitUpsertBookConsumer(cfg, ragProcessor)
	ragAPI := bootstrap.InitRagAPI(ragService)

	bootstrap.AppRun(ragAPI, addConsumer)
}
