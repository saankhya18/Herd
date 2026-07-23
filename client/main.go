package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"herd/common"
	pb "herd/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {

	// Connect to the daemon.
	conn, err := grpc.NewClient(
		common.DaemonHost+":"+common.DaemonPort,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close() // Close the connection when the program exits.

	// Create a client that can call the daemon's RPC functions.
	client := pb.NewNodeServiceClient(conn)

	// Give the RPC 5 seconds to complete before timing out.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Ask the daemon to start a job.
	reply, err := client.StartJob(ctx, &pb.JobRequest{
		Image: "ubuntu:latest",
	})
	if err != nil {
		log.Fatal(err)
	}

	// Print the daemon's response.
	fmt.Println("Success:", reply.Success)
	fmt.Println("Message:", reply.Message)
}
