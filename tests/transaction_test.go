package tests

import (
	"context"
	"testing"

	pb "pragma/transaction"
	"google.golang.org/grpc"
)

func TestTransaction(t *testing.T) {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err!= nil {
		t.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	client := pb.NewTransactionServiceClient(conn)
	req := &pb.TransactionRequest{AccountId: "123", Amount: 100.0}
	resp, err := client.Transaction(context.Background(), req)
	if err!= nil {
		t.Fatalf("could not greet: %v", err)
	}
	if resp.Status!= "SUCCESS" {
		t.Fatalf("expected SUCCESS, got %s", resp.Status)
	}
}