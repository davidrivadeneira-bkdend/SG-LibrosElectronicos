package models

// Struct.-
type Prestamo struct {
	ID              int
	UsuarioID       int
	LibroID         int
	FechaPrestamo   string
	FechaDevolucion string
	Estado          string
}
