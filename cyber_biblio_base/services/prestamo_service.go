package services

import (
	"cyber_biblio_base/models"
	"errors"
)

// Contructor.-
type PrestamoService struct {
	prestamos []models.Prestamo
}

// Creacion de Préstamo
func NewPrestamoService() *PrestamoService {
	return &PrestamoService{
		prestamos: []models.Prestamo{},
	}
}
func (s *PrestamoService) CrearPrestamo(p models.Prestamo, libroDisponible bool) error {

	if !libroDisponible {
		return errors.New("el libro no está disponible para préstamo")
	}

	p.Estado = "Activo"

	s.prestamos = append(s.prestamos, p)

	return nil
}
func (s *PrestamoService) ListarPrestamos() []models.Prestamo {
	return s.prestamos
}
