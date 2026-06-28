package models

type Descarga struct {
	ID        int
	UsuarioID int
	LibroID   int
	Fecha     string
	IPCliente string
}
