package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/xistey/ecommerce-api/internal/db"
)

func GetProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query("SELECT id, name, description, price, category, stock, created_at, updated_at FROM products ORDER BY created_at DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var products []map[string]interface{}
	for rows.Next() {
		var id, stock int
		var name, description, category, createdAt, updatedAt string
		var price float64
		if err := rows.Scan(&id, &name, &description, &price, &category, &stock, &createdAt, &updatedAt); err != nil {
			continue
		}
		products = append(products, map[string]interface{}{
			"id": id, "name": name, "description": description,
			"price": price, "category": category, "stock": stock,
			"created_at": createdAt, "updated_at": updatedAt,
		})
	}

	writeJSON(w, http.StatusOK, products)
}

func CreateProduct(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
		Category    string  `json:"category"`
		Stock       int     `json:"stock"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(input.Name) == "" {
		http.Error(w, `{"error":"Name is required"}`, http.StatusBadRequest)
		return
	}
	if input.Price < 0 {
		http.Error(w, `{"error":"Price must be >= 0"}`, http.StatusBadRequest)
		return
	}

	result, err := db.DB.Exec(
		"INSERT INTO products (name, description, price, category, stock) VALUES (?, ?, ?, ?, ?)",
		input.Name, input.Description, input.Price, input.Category, input.Stock,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	w.WriteHeader(http.StatusCreated)
	writeJSON(w, http.StatusCreated, map[string]interface{}{"id": id, "message": "Product created"})
}

func GetProduct(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/products/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
		return
	}

	var name, description, category, createdAt, updatedAt string
	var stock int
	var price float64
	err = db.DB.QueryRow(
		"SELECT id, name, description, price, category, stock, created_at, updated_at FROM products WHERE id = ?", id,
	).Scan(&id, &name, &description, &price, &category, &stock, &createdAt, &updatedAt)
	if err != nil {
		http.Error(w, `{"error":"Product not found"}`, http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"id": id, "name": name, "description": description,
		"price": price, "category": category, "stock": stock,
		"created_at": createdAt, "updated_at": updatedAt,
	})
}
