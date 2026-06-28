package models

import "fmt"

// Struct.-
// Llamado
type LibroEPUB struct {
	LibroBase
}

// Metodos.-
func (l LibroEPUB) ObtenerTitulo() string {
	return l.Titulo
}

func (l LibroEPUB) ObtenerFormato() string {
	return "EPUB"
}

func (l LibroEPUB) MostrarInformacion() string {
	return fmt.Sprintf(
		"Libro: %s | Autor: %s | Formato: %s",
		l.Titulo,
		l.Autor,
		l.ObtenerFormato(),
	)
}

func (l LibroEPUB) Descargar() string {
	return fmt.Sprintf(
		"Iniciando descarga del libro '%s' en formato EPUB",
		l.Titulo,
	)
}
