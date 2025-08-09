package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"context"
	"go-stock-app/models"
	"go-stock-app/repositories"

	"github.com/gorilla/mux"
)

func GetAllStocks(w http.ResponseWriter, r *http.Request) {
	stocks, err := repositories.GetAllStocks(context.Background())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(stocks)
}

func GetStockByID(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	stock, err := repositories.GetStockById(context.Background(), id)
	if err != nil {
		http.Error(w, "Stock not found", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(stock)

}

func CreateStock(w http.ResponseWriter, r *http.Request) {
	var s models.Stock
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if err := repositories.InsertStock(context.Background(), &s); err != nil {
		http.Error(w, "Invalid insert body", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(s)
}

func UpdateStock(w http.ResponseWriter, r *http.Request) {
	var s models.Stock
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := repositories.UpdateStock(context.Background(), &s); err != nil {
		http.Error(w, "Failed to update stock", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(s)
}

func DeleteStock(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := repositories.DeleteStock(context.Background(), id); err != nil {
		http.Error(w, "Failed to delete stock", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "succesfully deleted", "http_status": http.StatusText(http.StatusOK)})

}
