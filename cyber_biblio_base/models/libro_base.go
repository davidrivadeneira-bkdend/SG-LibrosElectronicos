package models

// Struct.-
// Recurso general reutilisable
type LibroBase struct {
	ID              int     `json:"id"`
	Titulo          string  `json:"titulo"`
	Autor           string  `json:"autor"`
	ISBN            string  `json:"isbn"`
	AnioPublicacion int     `json:"anio_publicacion"`
	TamanoMB        float64 `json:"tamano_mb"`
	Disponible      bool    `json:"disponible"`
	CategoriaID     int     `json:"categoria_id"`
}
