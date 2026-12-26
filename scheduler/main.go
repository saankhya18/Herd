package main

import (
	"log"
	"net"
	"os"

	"herd/common"
	pb "herd/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: scheduler NODE_ADDRESS...")
	}

	s := &Scheduler{}

	for _, address := range os.Args[1:] {
		host, _, err := net.SplitHostPort(address)
		if err != nil || (host != "localhost" && !net.ParseIP(host).IsLoopback()) {
			log.Fatalf("invalid local worker address: %s", address)
		}

		conn, err := grpc.NewClient(address,
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Fatal(err)
		}
		defer conn.Close()

		s.nodes = append(s.nodes, node{
			address: address,
			client:  pb.NewNodeServiceClient(conn),
		})
	}

	lis, err := net.Listen("tcp",
		net.JoinHostPort(common.SchedulerHost, common.SchedulerPort))
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	pb.RegisterNodeServiceServer(server, s)

	log.Printf("listening on %s", lis.Addr())
	log.Fatal(server.Serve(lis))
}
