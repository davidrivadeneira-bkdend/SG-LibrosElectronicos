package services

import "cyber_biblio_base/models"

type LibroService interface {
	Crear(libro models.LibroBase) (models.LibroBase, error)
	Listar() ([]models.LibroBase, error)
	ObtenerPorID(id string) (models.LibroBase, error)
	Actualizar(id string, libro models.LibroBase) error
	Eliminar(id string) error

	// extras
	PorCategoria(id string) ([]models.LibroBase, error)
	Disponibles() ([]models.LibroBase, error)
	PorISBN(isbn string) (models.LibroBase, error)
}
