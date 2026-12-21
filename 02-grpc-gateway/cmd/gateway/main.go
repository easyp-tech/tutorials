package main

import (
	"context"
	"log"
	"net/http"
	"time"

	pb "example.com/hello/gen/hello/v1"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Локальный пример. Оба порта доступны только на этой машине.
	conn, err := grpc.NewClient("127.0.0.1:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()

	mux := runtime.NewServeMux()
	err = pb.RegisterGreeterServiceHandler(context.Background(), mux, conn)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("HTTP на", srv.Addr)
	return srv.ListenAndServe()
}
