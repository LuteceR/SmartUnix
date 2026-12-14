package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	"github.com/LuteceR/SmartUnix/internal/api/rag_service_api"
	server "github.com/LuteceR/SmartUnix/internal/api/rag_service_api"
	addconsumergo "github.com/LuteceR/SmartUnix/internal/consumer/add_consumer.go"
	"github.com/LuteceR/SmartUnix/internal/pb/rag"
	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const gRPCServerPort = ":50067"

func AppRun(ragAPI *rag_service_api.RagServiceAPI, addConsumer *addconsumergo.AddDocumentConsumer) {
	go addConsumer.Consume(context.Background())
	go func() {
		if err := runGRPCServer(ragAPI); err != nil {
			panic(fmt.Errorf("failed to run gRPC server: %v", err))
		}
	}()

	if err := runGatewayServer(); err != nil {
		panic(fmt.Errorf("failed to run gateway server: %v", err))
	}
}

func runGRPCServer(api *server.RagServiceAPI) error {
	lis, err := net.Listen("tcp", gRPCServerPort)
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	rag.RegisterRAGAssistanServiceServer(s, api)

	slog.Info("gRPC-server server listening on", "port", gRPCServerPort)
	return s.Serve(lis)
}

func runGatewayServer() error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	swaggerPath := os.Getenv("swaggerPath")
	if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
		panic(fmt.Errorf("swagger file not found: %s", swaggerPath))
	}

	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})

	r.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	err := rag.RegisterRAGAssistanServiceHandlerFromEndpoint(ctx, mux, gRPCServerPort, opts)
	if err != nil {
		panic(err)
	}

	r.Mount("/", mux)

	slog.Info("gRPC-Gateway server listening on :8082")
	return http.ListenAndServe(":8082", r)
}
