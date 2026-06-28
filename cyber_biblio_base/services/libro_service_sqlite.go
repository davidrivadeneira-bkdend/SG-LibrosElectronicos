package services

import (
	"cyber_biblio_base/database"
	"cyber_biblio_base/models"
)

type libroServiceSQLite struct{}

func NewLibroService() LibroService {
	return &libroServiceSQLite{}
}

// Crear.-
func (s *libroServiceSQLite) Crear(libro models.LibroBase) (models.LibroBase, error) {

	query := `
	INSERT INTO libros (
		titulo, autor, isbn, anio_publicacion,
		tamano_mb, disponible, categoria_id
	) VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := database.DB.Exec(query,
		libro.Titulo,
		libro.Autor,
		libro.ISBN,
		libro.AnioPublicacion,
		libro.TamanoMB,
		libro.Disponible,
		libro.CategoriaID,
	)

	if err != nil {
		return libro, err
	}

	id, _ := result.LastInsertId()
	libro.ID = int(id)

	return libro, nil
}

// Listar OvO
func (s *libroServiceSQLite) Listar() ([]models.LibroBase, error) {

	rows, err := database.DB.Query("SELECT * FROM libros")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var libros []models.LibroBase

	for rows.Next() {
		var l models.LibroBase
		rows.Scan(&l.ID, &l.Titulo, &l.Autor, &l.ISBN,
			&l.AnioPublicacion, &l.TamanoMB,
			&l.Disponible, &l.CategoriaID)

		libros = append(libros, l)
	}

	return libros, nil
}

// Listar por ID
func (s *libroServiceSQLite) ObtenerPorID(id string) (models.LibroBase, error) {

	var libro models.LibroBase

	err := database.DB.QueryRow(`
	SELECT * FROM libros WHERE id=?`, id).Scan(
		&libro.ID,
		&libro.Titulo,
		&libro.Autor,
		&libro.ISBN,
		&libro.AnioPublicacion,
		&libro.TamanoMB,
		&libro.Disponible,
		&libro.CategoriaID,
	)

	if err != nil {
		return libro, err
	}

	return libro, nil
}

// Actualizar
func (s *libroServiceSQLite) Actualizar(id string, libro models.LibroBase) error {

	query := `
	UPDATE libros SET
		titulo=?,
		autor=?,
		isbn=?,
		anio_publicacion=?,
		tamano_mb=?,
		disponible=?,
		categoria_id=?
	WHERE id=?
	`

	_, err := database.DB.Exec(
		query,
		libro.Titulo,
		libro.Autor,
		libro.ISBN,
		libro.AnioPublicacion,
		libro.TamanoMB,
		libro.Disponible,
		libro.CategoriaID,
		id,
	)

	return err
}

// Eliminar
func (s *libroServiceSQLite) Eliminar(id string) error {

	_, err := database.DB.Exec(`
	DELETE FROM libros WHERE id=?`, id)

	return err
}

// Categoria
func (s *libroServiceSQLite) PorCategoria(id string) ([]models.LibroBase, error) {

	rows, err := database.DB.Query(`
	SELECT * FROM libros WHERE categoria_id=?`, id)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var libros []models.LibroBase

	for rows.Next() {
		var l models.LibroBase

		rows.Scan(
			&l.ID,
			&l.Titulo,
			&l.Autor,
			&l.ISBN,
			&l.AnioPublicacion,
			&l.TamanoMB,
			&l.Disponible,
			&l.CategoriaID,
		)

		libros = append(libros, l)
	}

	return libros, nil
}

// Disponibles
func (s *libroServiceSQLite) Disponibles() ([]models.LibroBase, error) {

	rows, err := database.DB.Query(`
	SELECT * FROM libros WHERE disponible = 1`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var libros []models.LibroBase

	for rows.Next() {
		var l models.LibroBase

		rows.Scan(
			&l.ID,
			&l.Titulo,
			&l.Autor,
			&l.ISBN,
			&l.AnioPublicacion,
			&l.TamanoMB,
			&l.Disponible,
			&l.CategoriaID,
		)

		libros = append(libros, l)
	}

	return libros, nil
}

// ISBM
func (s *libroServiceSQLite) PorISBN(isbn string) (models.LibroBase, error) {

	var libro models.LibroBase

	err := database.DB.QueryRow(`
	SELECT * FROM libros WHERE isbn=?`, isbn).Scan(
		&libro.ID,
		&libro.Titulo,
		&libro.Autor,
		&libro.ISBN,
		&libro.AnioPublicacion,
		&libro.TamanoMB,
		&libro.Disponible,
		&libro.CategoriaID,
	)

	if err != nil {
		return libro, err
	}

	return libro, nil
}
