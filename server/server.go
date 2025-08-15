package main

import (
	"Auth/proto/gen/go"
	"context"
	"log"
	"net"
	"google.golang.org/grpc"
	"Auth/auth"
	"Auth/database"
	"gorm.io/gorm"
	"Auth/models"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	//"time"
)
type server struct {
	auth.UnimplementedAuthServiceServer
}



type fastcr struct{
	Email    string `gorm:"uniqueIndex"`
    Password string
}

func (s *server) SendUserLogData(ctx context.Context, req *auth.UserLogDataRequest) (*auth.UserLogDataResponse, error) {
	log.Print("Received string:", req.GetEmail())
	userData := fastcr{
        Email:    req.GetEmail(),
        Password: req.GetPassword(), // Note: In real implementation, password should be hashed
    }
	token, err := middleware.CreateToken(middleware.UserLog(userData))
	if err != nil{
		status.Error(404, "blya")
	}
	return &auth.UserLogDataResponse{
		Token :token,
	}, nil
}

func (s *server) SaveUser(ctx context.Context, req *auth.SaveUserRequest) (*auth.SaveUserResponse, error) {
    // 1. Input validation
	
	if req.Email == "" || req.Password == "" {
        return nil, status.Error(codes.InvalidArgument, "email and password are required")
    }

    // 2. Password hashing
    hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.MinCost)
    if err != nil {
        log.Printf("Failed to hash password: %v", err)
        return nil, status.Error(codes.Internal, "failed to process password")
    }

    // 3. Prepare user data
    userData := models.LogData{
        Email:    req.Email,
        Password: string(hash), // Store hashed password, not plaintext
    }

    // 4. Database operation 	
    db := database.GetDB()
    if db == nil {
        log.Println("Database connection is nil")
        return nil, status.Error(codes.Internal, "database connection error")
    }
    result := db.WithContext(ctx).Create(&userData)
    if result.Error != nil {
        log.Printf("Failed to create user: %v", result.Error)
        return nil, status.Error(codes.Internal, "failed to create user")
    }
    // 5. Success response
    return &auth.SaveUserResponse{
        Message: "User created successfully",// Assuming your model has an ID field
    }, result.Error
}
var (
	db *gorm.DB
)

func main() {
    // Connect to the database first
    if err := database.Connect(); err != nil {
        log.Fatalf("Database connection failed: %v", err)
    }

    // Now get DB instance (optional if you always use database.GetDB() directly)
    db = database.GetDB()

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
