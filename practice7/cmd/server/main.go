package main

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
	pb "practice7/proto"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:50051")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	server := grpc.NewServer()
	pb.RegisterMediaServiceServer(server, newService())
	reflection.Register(server)
	log.Println("[SERVER] Media Processing gRPC service listening on :50051")
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
