package main

import (
	"context"
	"log"
	"time"

	"github.com/lb21z855/go_minknow/proto/minknow_api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Connect to minknow server (assuming local server at :50051)
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Create the client for Manager service
	managerClient := minknow_api.NewManagerServiceClient(conn)

	// Make a request to get service status
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	response, err := managerClient.GetServiceStatus(ctx, &minknow_api.GetServiceStatusRequest{})
	if err != nil {
		log.Fatalf("Service call failed: %v", err)
	}

	log.Printf("Service status OK! Version: %s, State: %v",
		response.GetVersion(),
		response.GetState())
}