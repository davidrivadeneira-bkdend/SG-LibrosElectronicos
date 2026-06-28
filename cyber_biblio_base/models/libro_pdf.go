package models

import "fmt"

// Struct.-
// Llamado
type LibroPDF struct {
	LibroBase
}

// Metodos.-
func (l LibroPDF) ObtenerTitulo() string {
	return l.Titulo
}

func (l LibroPDF) ObtenerFormato() string {
	return "PDF"
}

func (l LibroPDF) MostrarInformacion() string {
	return fmt.Sprintf(
		"Libro: %s | Autor: %s | Formato: %s",
		l.Titulo,
		l.Autor,
		l.ObtenerFormato(),
	)
}

func (l LibroPDF) Descargar() string {
	return fmt.Sprintf(
		"Iniciando descarga del libro '%s' en formato PDF",
		l.Titulo,
	)
}
