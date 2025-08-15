package main

import (
	"Auth/proto/gen/go"
	"context"
	"log"
	"net"
	"google.golang.org/grpc"
	"Auth/auth"

)
type server struct {
	auth.UnimplementedAuthServiceServer
}

type LogData struct{
	Email string `json:"email"`
	Password string `json:"password"` 
}
func (s *server) SendUserLogData(ctx context.Context, req *auth.UserLogDataRequest) (*auth.UserLogDataResponse, error) {
	log.Print("Received string:", req.GetEmail())
	userData := LogData{
        Email:    req.GetEmail(),
        Password: req.GetPassword(), // Note: In real implementation, password should be hashed
    }
	token, err := middleware.CreateToken(middleware.UserLog(userData))
	if err != nil{
		log.Fatal("Some shit occured", err)
	}
	return &auth.UserLogDataResponse{
		Token :token,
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