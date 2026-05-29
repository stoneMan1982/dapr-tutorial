package main

import (
	"context"
	"dapr-tutorial/api/user/v1"
	"dapr-tutorial/internal/handler"
	"dapr-tutorial/internal/user/repository"
	"dapr-tutorial/internal/user/service"
	"dapr-tutorial/pkg/config"
	"dapr-tutorial/pkg/db/mongo"
	"fmt"
	"net"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Load config
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	// Connect to MongoDB
	db, err := mongo.NewMongo(cfg.MongoConfig)
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := db.Disconnect(); err != nil {
			panic(err)
		}
	}()

	fmt.Println("Connected to MongoDB!")

	// Setup repository, service, and handler
	usrRepo := repository.NewUserRepository(db.Database())
	usrSvc := service.NewUserService(usrRepo)
	grpcHandler := handler.NewUserGRPCHandler(usrSvc)

	// Create gRPC server
	grpcServer := grpc.NewServer()
	userv1.RegisterUserServiceServer(grpcServer, grpcHandler)

	// Start gRPC server in a goroutine
	grpcAddr := ":50051"
	go func() {
		listener, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			panic(fmt.Sprintf("failed to listen on %s: %v", grpcAddr, err))
		}
		fmt.Printf("gRPC server listening on %s\n", grpcAddr)
		if err := grpcServer.Serve(listener); err != nil {
			panic(fmt.Sprintf("gRPC server error: %v", err))
		}
	}()

	// Create HTTP Gateway
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	err = userv1.RegisterUserServiceHandlerFromEndpoint(ctx, mux, "localhost:50051", opts)
	if err != nil {
		panic(fmt.Sprintf("failed to register gateway: %v", err))
	}

	// Start HTTP server
	httpAddr := ":8080"
	fmt.Printf("HTTP Gateway listening on http://localhost:8080\n")
	fmt.Printf("\nAvailable endpoints:\n")
	fmt.Printf("  POST   /v1/users          - Create user\n")
	fmt.Printf("  GET    /v1/users/{id}    - Get user\n")
	fmt.Printf("  PATCH  /v1/users/{id}    - Update user\n")
	fmt.Printf("  DELETE /v1/users/{id}    - Delete user\n")
	fmt.Printf("  GET    /v1/users         - List users\n\n")

	if err := http.ListenAndServe(httpAddr, mux); err != nil {
		panic(fmt.Sprintf("HTTP server error: %v", err))
	}
}

