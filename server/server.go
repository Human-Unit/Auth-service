package main

import (
	"Auth/proto/gen/go"
	"context"
	"log"
	"net"
	"google.golang.org/grpc"
	

)
type server struct {
	auth.UnimplementedAuthServiceServer
}

func (s *server) SendString(ctx context.Context, req *auth.SendStringRequest) (*auth.SendStringResponse, error) {
	log.Print("Received string:", req.GetValue())
	return &auth.SendStringResponse{
		Acknowledgment: "Received: " + req.GetValue() + "Well, guess it works now",
	}, nil
}

func main() {
	// Create TCP listener
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Create gRPC server instance
	s := grpc.NewServer()

	// Register your service
	auth.RegisterAuthServiceServer(s, &server{})

	// Start serving
	log.Println("gRPC server listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}