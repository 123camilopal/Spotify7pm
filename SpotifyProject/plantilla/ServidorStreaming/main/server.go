package main

import (
	"fmt"
	"log"
	"net"

	"streaming-server/service"

	pb "streaming-server/proto"

	"google.golang.org/grpc"
)

func main() {
	fmt.Println("📡 Servidor de streaming iniciado en el puerto 50052...")
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("No se pudo escuchar en el puerto 50052: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterStreamingServiceServer(s, &service.StreamingServiceServer{})

	if err := s.Serve(lis); err != nil {
		log.Fatalf("Fallo al servir: %v", err)
	}
}
