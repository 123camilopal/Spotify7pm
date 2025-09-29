package service

import (
	"fmt"
	"io"
	"log"
	"os"

	pb "streaming-server/proto"
)

type StreamingServiceServer struct {
	pb.UnimplementedStreamingServiceServer
}

func (s *StreamingServiceServer) StreamSongAudio(req *pb.SongRequest, stream pb.StreamingService_StreamSongAudioServer) error {
	fmt.Printf(">> RPC: StreamSongAudio llamada con ID %d\n", req.CancionId)

	fileName := fmt.Sprintf("%d.mp3", req.CancionId)

	err := streamAudioFile(fileName, func(chunk []byte) error {
		return stream.Send(&pb.AudioChunk{Data: chunk})
	})

	if err != nil {
		log.Printf("❌ Error al hacer streaming: %v", err)
		return err
	}

	fmt.Println("✅ Streaming completo.")
	return nil
}

// 👇 Función integrada directamente
func streamAudioFile(fileName string, sendChunk func([]byte) error) error {
	log.Printf("🎶 Canción solicitada: %s", fileName)

	// Ruta base local
	file, err := os.Open("audios/" + fileName)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el archivo: %w", err)
	}
	defer file.Close()

	buffer := make([]byte, 64*1024) // 64 KB por fragmento
	fragmento := 0

	for {
		n, err := file.Read(buffer)
		if err == io.EOF {
			log.Println("🎼 Canción enviada completamente.")
			break
		}
		if err != nil {
			return fmt.Errorf("error leyendo el archivo: %w", err)
		}

		fragmento++
		log.Printf("📤 Fragmento #%d leído (%d bytes). Enviando...", fragmento, n)

		if err := sendChunk(buffer[:n]); err != nil {
			return fmt.Errorf("error enviando el fragmento #%d: %w", fragmento, err)
		}
	}

	return nil
}
