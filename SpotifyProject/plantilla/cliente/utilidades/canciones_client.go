package utilidades

import (
	"context"

	pb "song-server/proto"

	"google.golang.org/grpc"
)

type SongClient struct {
	client pb.SongServiceClient
}

func NuevoSongClient() (*SongClient, error) {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	return &SongClient{client: pb.NewSongServiceClient(conn)}, nil
}

func (s *SongClient) ListarGeneros() ([]*pb.GeneroDTO, error) {
	resp, err := s.client.ListGenres(context.Background(), &pb.Empty{})
	if err != nil {
		return nil, err
	}
	return resp.Generos, nil
}

func (s *SongClient) ListarCancionesPorGenero(id int32) ([]*pb.CancionDTO, error) {
	resp, err := s.client.ListSongsByGenre(context.Background(), &pb.GenreRequest{GeneroId: id})
	if err != nil {
		return nil, err
	}
	return resp.Canciones, nil
}

func (s *SongClient) ObtenerDetallesCancion(id int32) (*pb.CancionDTO, error) {
	return s.client.GetSongDetails(context.Background(), &pb.SongRequest{CancionId: id})
}
