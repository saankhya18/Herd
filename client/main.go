package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"time"

	"herd/common"
	pb "herd/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		log.Fatal("usage: client IMAGE [GPUS]")
	}

	var gpus int64

	if len(os.Args) == 3 {
		n, err := strconv.ParseInt(os.Args[2], 10, 32)
		if err != nil || n < 0 {
			log.Fatal("invalid GPU count")
		}
		gpus = n
	}

	conn, err := grpc.NewClient(
		net.JoinHostPort(common.SchedulerHost, common.SchedulerPort),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := pb.NewNodeServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	reply, err := client.StartJob(ctx, &pb.JobRequest{
		Image: os.Args[1],
		Gpus:  int32(gpus),
	})
	if err != nil {
		log.Fatal(err)
	}

	if reply.GetNode() != "" {
		fmt.Fprintln(os.Stderr, "node:", reply.GetNode())
	}
	fmt.Println(reply.Message)
}
