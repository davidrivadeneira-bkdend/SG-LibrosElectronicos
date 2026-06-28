package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

// Conectar a SQLite
func Connect() error {

	var err error

	DB, err = sql.Open("sqlite", "cyber_biblio_base.db")
	if err != nil {
		return err
	}

	err = DB.Ping()
	if err != nil {
		return err
	}

	fmt.Println("SQLite conectado correctamente")

	err = createTables()
	if err != nil {
		return err
	}

	err = seedCategorias()
	if err != nil {
		return err
	}

	err = seedLibros()
	if err != nil {
		return err
	}

	return nil
}

// Crear tablas
func createTables() error {

	queryCategorias := `
	CREATE TABLE IF NOT EXISTS categorias (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT NOT NULL UNIQUE,
		descripcion TEXT
	);
	`

	_, err := DB.Exec(queryCategorias)
	if err != nil {
		return fmt.Errorf("error creando tabla categorias: %v", err)
	}

	fmt.Println("Tabla categorias lista")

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
		return fmt.Errorf("error creando tabla libros: %v", err)
	}

	fmt.Println("Tabla libros lista")

	return nil
}

// Insertar categorías iniciales
func seedCategorias() error {

	var total int

	err := DB.QueryRow(
		"SELECT COUNT(*) FROM categorias",
	).Scan(&total)

	if err != nil {
		return err
	}

	if total > 0 {
		return nil
	}

	categorias := []struct {
		Nombre      string
		Descripcion string
	}{
		{
			"Programación",
			"Libros sobre desarrollo de software y lenguajes de programación",
		},
		{
			"Bases de Datos",
			"Libros sobre SQL y administración de bases de datos",
		},
		{
			"Redes",
			"Libros sobre redes y protocolos de comunicación",
		},
		{
			"Ciberseguridad",
			"Libros sobre seguridad informática y hacking ético",
		},
		{
			"Inteligencia Artificial",
			"Libros sobre IA, Machine Learning y Deep Learning",
		},
	}

	for _, categoria := range categorias {

		_, err := DB.Exec(
			`
			INSERT INTO categorias(
				nombre,
				descripcion
			)
			VALUES (?, ?)
			`,
			categoria.Nombre,
			categoria.Descripcion,
		)

		if err != nil {
			return err
		}
	}

	fmt.Println("Categorias iniciales cargadas")

	return nil
}

// Insertar libros iniciales
func seedLibros() error {

	var total int

	err := DB.QueryRow(
		"SELECT COUNT(*) FROM libros",
	).Scan(&total)

	if err != nil {
		return err
	}

	if total > 0 {
		return nil
	}

	libros := []struct {
		Titulo          string
		Autor           string
		ISBN            string
		AnioPublicacion int
		TamanoMB        float64
		Disponible      bool
		CategoriaID     int
	}{
		{"Learning Go", "Jon Bodner", "9781098139298", 2021, 12.5, true, 1},
		{"The Go Programming Language", "Alan Donovan", "9780134190440", 2015, 15.2, true, 1},
		{"Go Web Programming", "Sau Sheong Chang", "9781617292569", 2016, 14.3, true, 1},
		{"SQL Fundamentals", "John Patrick", "9780131407336", 2018, 10.5, true, 2},
		{"Database Systems", "Thomas Connolly", "9780132943260", 2019, 18.4, true, 2},
		{"SQLite Essentials", "Rick Silva", "9781784397825", 2017, 7.1, true, 2},
		{"Computer Networking", "James Kurose", "9780133594140", 2020, 20.3, true, 3},
		{"TCP/IP Illustrated", "Richard Stevens", "9780201633467", 2011, 16.0, true, 3},
		{"CCNA Routing and Switching", "Todd Lammle", "9781119288281", 2020, 19.1, true, 3},
		{"Network Security Essentials", "William Stallings", "9780134527338", 2020, 13.8, true, 4},
		{"The Web Application Hacker Handbook", "Dafydd Stuttard", "9781118026472", 2014, 17.9, true, 4},
		{"Hacking: The Art of Exploitation", "Jon Erickson", "9781593271442", 2018, 16.8, true, 4},
		{"Practical Malware Analysis", "Michael Sikorski", "9781593272906", 2012, 21.0, true, 4},
		{"Artificial Intelligence: A Modern Approach", "Russell y Norvig", "9780134610993", 2021, 25.2, true, 5},
		{"Hands-On Machine Learning", "Aurélien Géron", "9781492032649", 2022, 22.4, true, 5},
		{"Deep Learning", "Ian Goodfellow", "9780262035613", 2017, 24.8, true, 5},
		{"Python Machine Learning", "Sebastian Raschka", "9781789955750", 2020, 19.6, true, 5},
		{"Clean Code", "Robert C. Martin", "9780132350884", 2008, 11.5, true, 1},
		{"Design Patterns", "Erich Gamma", "9780201633610", 1994, 14.7, true, 1},
		{"Introduction to Algorithms", "Thomas H. Cormen", "9780262046305", 2022, 32.0, true, 1},
	}

	for _, libro := range libros {

		_, err := DB.Exec(
			`
			INSERT INTO libros (
				titulo,
				autor,
				isbn,
				anio_publicacion,
				tamano_mb,
				disponible,
				categoria_id
			)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			`,
			libro.Titulo,
			libro.Autor,
			libro.ISBN,
			libro.AnioPublicacion,
			libro.TamanoMB,
			libro.Disponible,
			libro.CategoriaID,
		)

		if err != nil {
			return err
		}
	}

	fmt.Println("20 libros iniciales cargados")

	return nil
}

// Test simple de conexión
func TestConnection() error {

	_, err := DB.Query("SELECT 1")
	if err != nil {
		return err
	}

	fmt.Println("Consulta SQLite OK")

	return nil
}
