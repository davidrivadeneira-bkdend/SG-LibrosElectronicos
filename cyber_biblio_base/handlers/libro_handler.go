package handlers

import (
	"cyber_biblio_base/models"
	"cyber_biblio_base/services"
	"encoding/json"
	"net/http"
)

var libroService services.LibroService = services.NewLibroService()

// Crear
func CrearLibro(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var libro models.LibroBase

	if err := json.NewDecoder(r.Body).Decode(&libro); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	result, err := libroService.Crear(libro)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(result)
}

// Listar
func ObtenerLibros(w http.ResponseWriter, r *http.Request) {

	libros, err := libroService.Listar()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(libros)
}

// Por ID
func ObtenerLibroPorID(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	libro, err := libroService.ObtenerPorID(id)
	if err != nil {
		http.Error(w, "Libro no encontrado", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(libro)
}

// Actualizar
func ActualizarLibro(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPut {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")

	var libro models.LibroBase

	if err := json.NewDecoder(r.Body).Decode(&libro); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	err := libroService.Actualizar(id, libro)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"mensaje": "Libro actualizado correctamente",
	})
}

// Eliminar
func EliminarLibro(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodDelete {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")

	err := libroService.Eliminar(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"mensaje": "Libro eliminado correctamente",
	})
}

// Categoria
func LibrosPorCategoria(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	libros, err := libroService.PorCategoria(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(libros)
}

// Disponibles
func LibrosDisponibles(w http.ResponseWriter, r *http.Request) {

	libros, err := libroService.Disponibles()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(libros)
}

// ISBN
func LibroPorISBN(w http.ResponseWriter, r *http.Request) {

	isbn := r.URL.Query().Get("isbn")

	libro, err := libroService.PorISBN(isbn)
	if err != nil {
		http.Error(w, "Libro no encontrado", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(libro)
}
