package database

func SeedCategorias() {

	var count int

	DB.QueryRow(
		"SELECT COUNT(*) FROM categorias",
	).Scan(&count)

	// evitar duplicados
	if count > 0 {
		return
	}

	categorias := []struct {
		nombre      string
		descripcion string
	}{
		{
			"Programación",
			"Libros sobre desarrollo de software y lenguajes de programación",
		},
		{
			"Bases de Datos",
			"Libros relacionados con SQL, NoSQL y administración de bases de datos",
		},
		{
			"Redes",
			"Libros sobre redes, protocolos y comunicaciones",
		},
		{
			"Ciberseguridad",
			"Libros sobre seguridad informática y hacking ético",
		},
		{
			"Inteligencia Artificial",
			"Libros relacionados con IA, Machine Learning y Deep Learning",
		},
	}

	for _, categoria := range categorias {

		DB.Exec(
			`
			INSERT INTO categorias(
				nombre,
				descripcion
			)
			VALUES (?, ?)
			`,
			categoria.nombre,
			categoria.descripcion,
		)
	}
}
