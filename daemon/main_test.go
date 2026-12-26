package main

import (
	"testing"

	pb "herd/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestStartJobRejectsInvalidImage(t *testing.T) {
	for _, image := range []string{"", " ", "--privileged"} {
		_, err := (&Server{}).StartJob(t.Context(), &pb.JobRequest{Image: image})

		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("image %q: got %v, want InvalidArgument", image, err)
		}
	}
}
