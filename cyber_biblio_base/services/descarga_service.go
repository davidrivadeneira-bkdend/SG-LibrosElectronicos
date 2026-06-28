package services

import (
	"cyber_biblio_base/models"
	"fmt"
	"time"
)

type DescargaService struct {
	descargas chan models.Descarga
}

func NewDescargaService(buffer int) *DescargaService {
	return &DescargaService{
		descargas: make(chan models.Descarga, buffer),
	}
}

// Goroutine
func (s *DescargaService) ProcesarDescargas() {
	for d := range s.descargas {
		fmt.Printf("Procesando descarga del libro %d para usuario %d\n", d.LibroID, d.UsuarioID)
		time.Sleep(2 * time.Second)
		fmt.Println("Descarga completada:", d.ID)
	}
}
func (s *DescargaService) NuevaDescarga(d models.Descarga) {
	s.descargas <- d
}
