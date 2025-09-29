package controller

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"local-client/utilidades"
	pb "song-server/proto"
	cliente "song-server/serviciosCancion"
)

func MostrarMenuPrincipal() {
	songClient, err := utilidades.NuevoSongClient()
	if err != nil {
		fmt.Println("Error conectando al servidor de canciones:", err)
		return
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n\t\t Spotify")
		fmt.Println("1. Ver géneros")
		fmt.Println("2. Salir")
		fmt.Print("Seleccione una opción: ")

		op := leerOpcion(reader)

		switch op {
		case 1:
			mostrarGeneros(songClient, reader)
		case 2:
			fmt.Println("👋 Hasta luego.")
			return
		default:
			fmt.Println("Opción inválida.")
		}
	}
}

func mostrarGeneros(client *utilidades.SongClient, reader *bufio.Reader) {
	generos, err := client.ListarGeneros()
	if err != nil {
		fmt.Println("Error al listar géneros:", err)
		return
	}
	fmt.Println("\n\t\t Spotify")
	for {
		for i, g := range generos {
			fmt.Printf("%d. %s\n", i+1, g.Nombre)
		}
		fmt.Printf("%d. Atrás\n", len(generos)+1)
		fmt.Print("Seleccione una opción: ")

		op := leerOpcion(reader)

		if op == len(generos)+1 {
			break
		}
		if op >= 1 && op <= len(generos) {
			mostrarCancionesPorGenero(client, generos[op-1], reader)
		} else {
			fmt.Println("Opción inválida.")
		}
	}
}

func mostrarCancionesPorGenero(client *utilidades.SongClient, genero *pb.GeneroDTO, reader *bufio.Reader) {
	canciones, err := client.ListarCancionesPorGenero(genero.Id)
	if err != nil {
		fmt.Println("Error al listar canciones:", err)
		return
	}

	for {
		fmt.Printf("\nGénero: %s:\n", genero.Nombre)
		for i, c := range canciones {
			fmt.Printf("%d. %s - %s\n", i+1, c.Titulo, c.Artista)
		}
		fmt.Printf("%d. Atrás\n", len(canciones)+1)
		fmt.Print("Seleccione una opción: ")

		op := leerOpcion(reader)

		if op == len(canciones)+1 {
			break
		}
		if op >= 1 && op <= len(canciones) {
			mostrarDetalleCancion(canciones[op-1], reader)
		} else {
			fmt.Println("Opción inválida.")
		}
	}
}

func mostrarDetalleCancion(cancion *pb.CancionDTO, reader *bufio.Reader) {
	fmt.Println("\n\t\t Spotify")
	fmt.Printf("\nCanción: %s - %s\n", cancion.Artista, cancion.Titulo)
	fmt.Println("\n\t • Título de la canción:  ", cancion.Titulo)
	fmt.Println("\t • Artista / Banda: ", cancion.Artista)
	fmt.Println("\t • Álbum:                 ", cancion.Album)
	fmt.Println("\t • Año de lanzamiento:     ", cancion.Anio)
	fmt.Println("\t • Duración:", cancion.Duracion)

	fmt.Print("\n1. Reproducir")
	fmt.Print("\n2. Salir\n")
	fmt.Print("Seleccione una opción: ")

	op := leerOpcion(reader)

	switch op {
	case 1:
		fmt.Println("\n\t\t Spotify")
		fmt.Printf("\nCanción: %s - %s\n", cancion.Artista, cancion.Titulo)
		fmt.Printf("\n\t\tReproduciendo canción")
		id := strconv.Itoa(cancion.Id)
		stream, err := cliente.AudioServiceClient.AudioService_EnviarCancionMedianteStreamServer(context.Background(), &cliente.PeticionDTO{Id: id})
		if err != nil {
			fmt.Println("⚠️ Error al solicitar el stream:", err)
			return
		}

		readerPipe, writerPipe := io.Pipe()
		canal := make(chan struct{})

		// Lanzar la reproducción con beep
		go utilidades.DecodificarReproducir(readerPipe, canal)

		// Recibir la canción por streaming
		utilidades.RecibirCancion(stream, writerPipe, canal)

		// Mostrar opción para salir después de reproducción
		fmt.Println("\n1. Volver al menú")
		for {
			fmt.Print("Seleccione una opción: ")
			if leerOpcion(reader) == 1 {
				break
			}
			fmt.Println("Opción inválida. Presione 1 para salir.")
		}
	case 2:
		return
	default:
		fmt.Println("Opción inválida.")
	}
}

func leerOpcion(reader *bufio.Reader) int {
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	opcion, err := strconv.Atoi(input)
	if err != nil {
		return -1 // Devuelve -1 si no es un número válido
	}
	return opcion
}
