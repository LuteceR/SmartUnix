package bootstrap

import (
	"fmt"
	"log"

	"github.com/LuteceR/SmartUnix/config"
	"github.com/LuteceR/SmartUnix/internal/vecstorage/qdrantstorage"
)

func InitVectorStorage(cfg *config.Config, host string, port int, collection string) *qdrantstorage.QdrantClient {
	cl, err := qdrantstorage.InitClient(host, port)
	if err != nil {
		log.Panicf(fmt.Sprintf("Error at initClient, %v", err))
		panic(err)
	}
	if cfg.Qdrant.VectorSize <= 0 {
		log.Panic("Qdrant vector_size must be greater than zero")
	}
	err = cl.CreateCollection(collection, uint64(cfg.Qdrant.VectorSize))
	if err != nil {
		log.Panicf(fmt.Sprintf("Error at creating collection, %v", err))
		panic(err)
	}
	return cl
}
