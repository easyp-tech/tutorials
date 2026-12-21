package main

import (
	"context"
	"log"
	"net"
	"strings"

	pb "example.com/hello/gen/hello/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type server struct {
	pb.UnimplementedGreeterServiceServer
}

func (server) SayHello(
	_ context.Context, req *pb.SayHelloRequest,
) (*pb.SayHelloResponse, error) {
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return nil, status.Error(codes.InvalidArgument, "укажите имя")
	}
	return &pb.SayHelloResponse{Message: "Привет, " + name + "!"}, nil
}

func main() {
	lis, err := net.Listen("tcp", "127.0.0.1:50051")
	if err != nil {
		log.Fatal(err)
	}
	s := grpc.NewServer()
	pb.RegisterGreeterServiceServer(s, server{})
	reflection.Register(s)
	log.Println("gRPC на", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
