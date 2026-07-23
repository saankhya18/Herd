package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"herd/common"
	pb "herd/proto"

	"google.golang.org/grpc"
)

type Server struct {
	// Required by gRPC. Our RPC functions (like StartJob) belong to this type.
	pb.UnimplementedNodeServiceServer
}

// Runs whenever another program calls StartJob().
func (s *Server) StartJob(ctx context.Context, req *pb.JobRequest) (*pb.JobReply, error) {
	fmt.Println("Starting:", req.Image)

	return &pb.JobReply{
		Success: true,
		Message: "OK",
	}, nil
}

func main() {
	// Start listening for incoming connections.
	lis, err := net.Listen("tcp", ":"+common.DaemonPort)
	if err != nil {
		log.Fatal(err)
	}

	// Create a gRPC server.
	server := grpc.NewServer()

	// Tell gRPC to use our Server for NodeService RPCs.
	pb.RegisterNodeServiceServer(server, &Server{})

	fmt.Printf("Daemon listening on %s:%s\n", common.DaemonHost, common.DaemonPort)

	// Start serving requests.
	log.Fatal(server.Serve(lis))
}