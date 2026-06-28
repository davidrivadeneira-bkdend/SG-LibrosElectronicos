package routers

import (
	"cyber_biblio_base/handlers"
	"net/http"
)

func SetupRoutes() {

	// Libros
	http.HandleFunc("/libros", handlers.ObtenerLibros)

	http.HandleFunc("/libros/crear", handlers.CrearLibro)

	http.HandleFunc("/libros/id", handlers.ObtenerLibroPorID)

	http.HandleFunc("/libros/actualizar", handlers.ActualizarLibro)

	http.HandleFunc("/libros/eliminar", handlers.EliminarLibro)

	http.HandleFunc("/libros/categoria", handlers.LibrosPorCategoria)

	http.HandleFunc("/libros/disponibles", handlers.LibrosDisponibles)

	http.HandleFunc("/libros/isbn", handlers.LibroPorISBN)

	// Categorías
	http.HandleFunc("/categorias", handlers.ObtenerCategorias)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("API Cyber_Biblio_Base activa"))
	})
}
