package model

type Cancion struct {
	ID       int32
	Titulo   string
	Artista  string
	Anio     int32
	Duracion string
	Album    string
	Genero   Genero
}
