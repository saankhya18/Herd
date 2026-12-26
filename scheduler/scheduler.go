package main

import (
	"context"

	pb "herd/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type node struct {
	address string
	client  pb.NodeServiceClient
}

type Scheduler struct {
	pb.UnimplementedNodeServiceServer
	nodes []node
}

func (s *Scheduler) StartJob(ctx context.Context, req *pb.JobRequest) (*pb.JobReply, error) {
	for _, n := range s.nodes {
		reply, err := n.client.StartJob(ctx, req)
		if status.Code(err) == codes.ResourceExhausted {
			continue
		}

		if err != nil {
			return nil, err
		}

		reply.Node = n.address
		return reply, nil
	}

	return nil, status.Error(codes.ResourceExhausted, "no available worker")
}
