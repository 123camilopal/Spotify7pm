package capacontroladores

import (
	canciondb "song-server/cancionDB"
	"song-server/model"
)

type SongController struct{}

func (c *SongController) ListarGeneros() []model.Genero {
	return canciondb.Generos
}

func (c *SongController) ListarCancionesPorGenero(generoID int32) []model.Cancion {
	var cancionesFiltradas []model.Cancion
	for _, c := range canciondb.Canciones {
		if c.Genero.ID == generoID {
			cancionesFiltradas = append(cancionesFiltradas, c)
		}
	}
	return cancionesFiltradas
}

func (c *SongController) ObtenerDetallesCancion(cancionID int32) *model.Cancion {
	for _, c := range canciondb.Canciones {
		if c.ID == cancionID {
			return &c
		}
	}
	return nil
}
