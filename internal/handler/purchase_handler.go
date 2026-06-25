package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"invest-search/internal/model"
	"invest-search/internal/service"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type ProfitResponse struct {
	PurchaseID   int64   `json:"purchase_id"`
	Profit       float64 `json:"profit"`
	CurrentPrice float64 `json:"current_price"`
}

type PurchaseHandler struct {
	svc *service.PurchaseService
}

func NewPurchaseHandler(svc *service.PurchaseService) *PurchaseHandler {
	return &PurchaseHandler{svc: svc}
}

func (h *PurchaseHandler) CreatePurchase(w http.ResponseWriter, r *http.Request) {
	var purchase model.Purchase

	if err := json.NewDecoder(r.Body).Decode(&purchase); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if purchase.Currency == "" {
		purchase.Currency = "USD"
	}

	// Временный userID = 1 (потом добавишь аутентификацию)
	if err := h.svc.AddPurchase(r.Context(), 1, &purchase); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(purchase)
}

func (h *PurchaseHandler) GetPurchases(w http.ResponseWriter, r *http.Request) {

	userID := int64(1)

	result, err := h.svc.GetUserPurchases(r.Context(), userID)

	if err != nil {
		http.Error(w, "Не удалось получить покупки"+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(&result); err != nil {
		http.Error(w, "Wrong Encode JSON"+err.Error(), http.StatusInternalServerError)
		return
	}

}

func (h *PurchaseHandler) GetProfit(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content_Type", "application/json")

	idStr := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idStr, 10, 64)

	if err != nil {

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid purchase ID format"})
		return
	}
	userID := int64(1)

	profit, currPrice, err := h.svc.CalculateProfit(r.Context(), userID, id)

	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid purchases not found"})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	response := ProfitResponse{

		PurchaseID:   id,
		Profit:       profit,
		CurrentPrice: currPrice,
	}

	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)

	}
}

func (h *PurchaseHandler) GetCachedProfit(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content_Type", "application/json")

	idStr := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idStr, 10, 64)

	if err != nil {

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid purchase ID format"})
		return
	}
	userID := int64(1)

	profit, currPrice, err := h.svc.GetCachedProfit(r.Context(), userID, id)

	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid purchases not found"})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	response := ProfitResponse{

		PurchaseID:   id,
		Profit:       profit,
		CurrentPrice: currPrice,
	}

	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)

	}
}
