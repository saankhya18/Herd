package main

import (
	"context"
	"log"
	"net"
	"strings"

	"herd/common"
	pb "herd/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedNodeServiceServer
}

func (s *Server) StartJob(ctx context.Context, req *pb.JobRequest) (*pb.JobReply, error) {
	image := req.GetImage()

	if strings.TrimSpace(image) == "" || strings.HasPrefix(image, "-") {
		return nil, status.Errorf(codes.InvalidArgument, "invalid image %q", image)
	}

	id, err := startContainer(ctx, image)
	if err != nil {
		if ctx.Err() != nil {
			return nil, status.FromContextError(ctx.Err()).Err()
		}
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	return &pb.JobReply{
		Success: true,
		Message: id,
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", net.JoinHostPort(common.DaemonHost, common.DaemonPort))
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	pb.RegisterNodeServiceServer(server, &Server{})

	log.Printf("listening on %s", lis.Addr())
	log.Fatal(server.Serve(lis))
}
