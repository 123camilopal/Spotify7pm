package utilidades

import (
	"fmt"
	"io"
	"log"
	"time"

	pb "song-server/serviciosCancion"

	"github.com/faiface/beep"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
)

// Decodifica y reproduce el audio en tiempo real desde el pipe reader
func DecodificarReproducir(reader io.Reader, canalSincronizacion chan struct{}) {
	streamer, format, err := mp3.Decode(io.NopCloser(reader))
	if err != nil {
		log.Fatalf("Error decodificando MP3: %v", err)
	}
	defer streamer.Close()

	// Inicializa el sistema de audio
	err = speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/2))
	if err != nil {
		log.Fatalf("Error inicializando speaker: %v", err)
	}

	// Reproduce la secuencia y cierra el canal cuando termine
	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		close(canalSincronizacion)
	})))
}

// Recibe la canción por stream, escribe en el pipe y sincroniza con la reproducción
func RecibirCancion(
	stream pb.AudioService_EnviarCancionMedianteStreamClient,
	writer *io.PipeWriter,
	canalSincronizacion chan struct{},
) {
	noFragmento := 0

	for {
		fragmento, err := stream.Recv()
		if err == io.EOF {
			fmt.Println("\nCanción recibida completamente.")
			writer.Close()
			break
		}
		if err != nil {
			log.Fatalf("Error recibiendo chunk: %v", err)
		}

		noFragmento++
		fmt.Printf("\nFragmento #%d recibido (%d bytes). Reproduciendo...\n", noFragmento, len(fragmento.Data))

		if _, err := writer.Write(fragmento.Data); err != nil {
			log.Printf("Error escribiendo en pipe: %v", err)
			break
		}
	}

	// Esperar que termine la reproducción
	<-canalSincronizacion
	fmt.Println("\nReproducción finalizada.")
}
