package database

import "log"

func CreateTables() {

	queryCategorias := `
	CREATE TABLE IF NOT EXISTS categorias (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT NOT NULL UNIQUE,
		descripcion TEXT
	);
	`

	_, err := DB.Exec(queryCategorias)
	if err != nil {
		log.Fatal(err)
	}

	queryLibros := `
	CREATE TABLE IF NOT EXISTS libros (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		titulo TEXT NOT NULL,
		autor TEXT NOT NULL,
		isbn TEXT UNIQUE,
		anio_publicacion INTEGER,
		tamano_mb REAL,
		disponible BOOLEAN,
		categoria_id INTEGER,
		FOREIGN KEY (categoria_id) REFERENCES categorias(id)
	);
	`

	_, err = DB.Exec(queryLibros)
	if err != nil {
		log.Fatal(err)
	}
}
