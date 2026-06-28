package services

import (
	"cyber_biblio_base/database"
	"cyber_biblio_base/models"
)

func ObtenerCategorias() ([]models.Categoria, error) {

	rows, err := database.DB.Query(`
		SELECT
			id,
			nombre,
			descripcion
		FROM categorias
		ORDER BY id
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var categorias []models.Categoria

	for rows.Next() {

		var categoria models.Categoria

		err := rows.Scan(
			&categoria.ID,
			&categoria.Nombre,
			&categoria.Descripcion,
		)

		if err != nil {
			return nil, err
		}

		categorias = append(categorias, categoria)
	}

	return categorias, nil
}
