package models

import "fmt"

// Struct.-
// Llamado
type LibroMOBI struct {
	LibroBase
}

// Metodos.-
func (l LibroMOBI) ObtenerTitulo() string {
	return l.Titulo
}

func (l LibroMOBI) ObtenerFormato() string {
	return "MOBI"
}

func (l LibroMOBI) MostrarInformacion() string {
	return fmt.Sprintf(
		"Libro: %s | Autor: %s | Formato: %s",
		l.Titulo,
		l.Autor,
		l.ObtenerFormato(),
	)
}

func (l LibroMOBI) Descargar() string {
	return fmt.Sprintf(
		"Iniciando descarga del libro '%s' en formato MOBI",
		l.Titulo,
	)
}
