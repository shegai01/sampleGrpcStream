package main

import (
	"fmt"
	"log"
	"net"

	"github.com/shegai01/sampleGrpcStream/internal/handlers"
	"github.com/shegai01/sampleGrpcStream/internal/proto"

	"google.golang.org/grpc"
)

func main() {

	fmt.Println("server strarting")
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	s := grpc.NewServer()
	server := handlers.NewProductsServer()
	proto.RegisterProductsServer(s, &server)

	if err := s.Serve(lis); err != nil {
		log.Fatalln("s.Serve(lis)", err)
	}
}
