package main

import (
	"fmt"
	"log"
	"net"

	capacontroladores "song-server/capaControladores"
	capafachadaservices "song-server/capaFachadaServices"
	pb "song-server/proto"

	"google.golang.org/grpc"
)

func main() {
	fmt.Println("🎵 Servidor de canciones iniciado en el puerto 50051...")
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("No se pudo escuchar en el puerto 50051: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterSongServiceServer(s, &capafachadaservices.SongServiceServer{
		Controller: &capacontroladores.SongController{},
	})

	if err := s.Serve(lis); err != nil {
		log.Fatalf("Fallo al servir: %v", err)
	}
}
