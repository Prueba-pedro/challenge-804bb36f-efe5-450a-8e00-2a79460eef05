package main

import (
	"context"
	"log"
	"net/http"
	"os"

	pb "pragma/transaction"
	"google.golang.org/grpc"
)

type server struct{}

func (s *server) Transaction(ctx context.Context, req *pb.TransactionRequest) (*pb.TransactionResponse, error) {
	// Implementación del servicio de transacciones
	return &pb.TransactionResponse{Status: "SUCCESS"}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err!= nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterTransactionServiceServer(s, &server{})
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err!= nil {
		log.Fatalf("failed to serve: %v", err)
	}
}