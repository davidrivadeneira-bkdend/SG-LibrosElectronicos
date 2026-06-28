package handlers

import (
	"cyber_biblio_base/services"
	"encoding/json"
	"net/http"
)

func ObtenerCategorias(w http.ResponseWriter, r *http.Request) {

	categorias, err := services.ObtenerCategorias()

	if err != nil {
		http.Error(
			w,
			"Error obteniendo categorías",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(categorias)
}
