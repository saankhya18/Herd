package main

import (
	"context"
	"testing"

	pb "herd/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type testWorker struct {
	code  codes.Code
	calls int
}

func (w *testWorker) StartJob(_ context.Context, _ *pb.JobRequest, _ ...grpc.CallOption) (*pb.JobReply, error) {
	w.calls++

	if w.code != codes.OK {
		return nil, status.Error(w.code, "worker error")
	}

	return &pb.JobReply{Success: true, Message: "container"}, nil
}

func TestPlacement(t *testing.T) {
	tests := []struct {
		name        string
		first       codes.Code
		second      codes.Code
		want        codes.Code
		wantNode    string
		secondCalls int
	}{
		{"first fit", codes.OK, codes.OK, codes.OK, "first", 0},
		{"fallback", codes.ResourceExhausted, codes.OK, codes.OK, "second", 1},
		{"all full", codes.ResourceExhausted, codes.ResourceExhausted, codes.ResourceExhausted, "", 1},
		{"no unsafe retry", codes.Unavailable, codes.OK, codes.Unavailable, "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			first := &testWorker{code: tt.first}
			second := &testWorker{code: tt.second}

			s := &Scheduler{
				nodes: []node{
					{address: "first", client: first},
					{address: "second", client: second},
				},
			}

			reply, err := s.StartJob(t.Context(), &pb.JobRequest{
				Image: "ubuntu:latest",
				Gpus:  1,
			})

			if status.Code(err) != tt.want {
				t.Fatalf("got %v, want %v", err, tt.want)
			}

			if reply.GetNode() != tt.wantNode {
				t.Errorf("got node %q, want %q", reply.GetNode(), tt.wantNode)
			}

			if first.calls != 1 || second.calls != tt.secondCalls {
				t.Errorf("unexpected call counts: %d, %d", first.calls, second.calls)
			}
		})
	}
}
