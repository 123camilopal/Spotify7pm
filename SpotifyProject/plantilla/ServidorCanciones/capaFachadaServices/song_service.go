package capafachadaservices

import (
	"context"
	"fmt"
	capacontroladores "song-server/capaControladores"

	pb "song-server/proto"
)

type SongServiceServer struct {
	pb.UnimplementedSongServiceServer
	Controller *capacontroladores.SongController
}

func (s *SongServiceServer) ListGenres(ctx context.Context, in *pb.Empty) (*pb.ListGenresResponse, error) {
	fmt.Println(">> RPC: ListGenres llamada")
	generos := s.Controller.ListarGeneros()

	var generosDTO []*pb.GeneroDTO
	for _, g := range generos {
		generosDTO = append(generosDTO, &pb.GeneroDTO{
			Id:     g.ID,
			Nombre: g.Nombre,
		})
	}
	return &pb.ListGenresResponse{Generos: generosDTO}, nil
}

func (s *SongServiceServer) ListSongsByGenre(ctx context.Context, req *pb.GenreRequest) (*pb.ListSongsResponse, error) {
	fmt.Printf(">> RPC: ListSongsByGenre llamada con ID %d\n", req.GeneroId)
	canciones := s.Controller.ListarCancionesPorGenero(req.GeneroId)

	var cancionesDTO []*pb.CancionDTO
	for _, c := range canciones {
		cancionesDTO = append(cancionesDTO, &pb.CancionDTO{
			Id:       c.ID,
			Titulo:   c.Titulo,
			Artista:  c.Artista,
			Album:    c.Album,
			Anio:     c.Anio,
			Duracion: c.Duracion,
			Genero: &pb.GeneroDTO{
				Id:     c.Genero.ID,
				Nombre: c.Genero.Nombre,
			},
		})
	}
	return &pb.ListSongsResponse{Canciones: cancionesDTO}, nil
}

func (s *SongServiceServer) GetSongDetails(ctx context.Context, req *pb.SongRequest) (*pb.CancionDTO, error) {
	fmt.Printf(">> RPC: GetSongDetails llamada con ID %d\n", req.CancionId)
	c := s.Controller.ObtenerDetallesCancion(req.CancionId)
	if c == nil {
		return nil, fmt.Errorf("canción no encontrada")
	}
	return &pb.CancionDTO{
		Id:       c.ID,
		Titulo:   c.Titulo,
		Artista:  c.Artista,
		Album:    c.Album,
		Anio:     c.Anio,
		Duracion: c.Duracion,
		Genero: &pb.GeneroDTO{
			Id:     c.Genero.ID,
			Nombre: c.Genero.Nombre,
		},
	}, nil
}
