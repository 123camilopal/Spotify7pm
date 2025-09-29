package canciondb

import "song-server/model"

var Generos = []model.Genero{
	{ID: 1, Nombre: "Salsa"},
	{ID: 2, Nombre: "Cumbia"},
	{ID: 3, Nombre: "Rock"},
}

var Canciones = []model.Cancion{
	{ID: 1, Titulo: "Aquel lugar", Artista: "Grupo Niche", Album: "Album prueba", Anio: 1995, Duracion: "3:50", Genero: Generos[0]},
	{ID: 2, Titulo: "La pollera colorá", Artista: "Totó la Momposina", Album: "Album prueba", Anio: 1975, Duracion: "4:10", Genero: Generos[1]},
	{ID: 3, Titulo: "Bohemian Rhapsody", Artista: "Queen", Album: "Album prueba", Anio: 1975, Duracion: "5:55", Genero: Generos[2]},
}
