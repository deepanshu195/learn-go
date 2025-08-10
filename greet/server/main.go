package main

import (
	"log"
	"net"

	pb "learn-go/greet/proto"

	"google.golang.org/grpc"
)

var add = "0.0.0.0:50051"

type server struct {
	pb.UnimplementedGreetServer // check the screentshot pb.UnimplementedGreetServer
	// pb.GreetServer
}

func main() {
	lis, err := net.Listen("tcp", add)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	log.Printf("Server starting at %v", lis.Addr())

	s := grpc.NewServer()
	pb.RegisterGreetServer(s, &server{})
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
