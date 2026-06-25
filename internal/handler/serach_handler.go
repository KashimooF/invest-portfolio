package handler

import (
	"encoding/json"
	"invest-search/internal/pricefetcher"
	"net/http"
)

func (h *PurchaseHandler) Search(w http.ResponseWriter, r *http.Request) {

	query := r.URL.Query().Get("q")

	if len(query) < 2 {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode([]pricefetcher.SkinportItem{})
		return
	}

	results, err := pricefetcher.SearchItems(r.Context(), query)

	if err != nil {

		http.Error(w, "Wrong search"+err.Error(), http.StatusInternalServerError)

	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(results); err != nil {

		http.Error(w, "Ошибка формирования ответа", http.StatusInternalServerError)
		return
	}
}
