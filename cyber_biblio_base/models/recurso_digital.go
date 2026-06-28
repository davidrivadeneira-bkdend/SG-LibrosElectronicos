package models

// Polimorfismo.-
// El sistema trabajara con cualquier tipo de fomrato de libro
type RecursoDigital interface {
	ObtenerTitulo() string
	ObtenerFormato() string
	MostrarInformacion() string
	Descargar() string
}
