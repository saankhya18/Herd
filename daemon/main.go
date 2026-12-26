package main

import (
	"context"
	"log"
	"net"
	"strings"
	"sync"

	"herd/common"
	pb "herd/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedNodeServiceServer
	gpuMu sync.Mutex
}

func (s *Server) StartJob(ctx context.Context, req *pb.JobRequest) (*pb.JobReply, error) {
	image := req.GetImage()
	count := int(req.GetGpus())

	if strings.TrimSpace(image) == "" || strings.HasPrefix(image, "-") {
		return nil, status.Errorf(codes.InvalidArgument, "invalid image %q", image)
	}

	if count < 0 {
		return nil, status.Error(codes.InvalidArgument, "negative GPU count")
	}

	var gpus []string

	if count > 0 {
		s.gpuMu.Lock()
		defer s.gpuMu.Unlock()

		free, err := freeGPUs(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil, status.FromContextError(ctx.Err()).Err()
			}
			return nil, status.Errorf(codes.Internal, "%v", err)
		}

		if len(free) < count {
			return nil, status.Errorf(codes.ResourceExhausted,
				"requested %d GPUs, %d available", count, len(free))
		}

		gpus = free[:count]
	}

	id, err := startContainer(ctx, image, gpus)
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
