package handlers

import (
	"encoding/json"
	"net/http"

	"ecommerce-api/config"
	"ecommerce-api/models"
)

// CreateProduct handles POST /products
func CreateProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var product models.Product

	// Read JSON body
	err := json.NewDecoder(r.Body).Decode(&product)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	query := `INSERT INTO products (name, price) VALUES ($1, $2) RETURNING id`

	err = config.DB.QueryRow(query, product.Name, product.Price).Scan(&product.ID)
	if err != nil {
		http.Error(w, "Failed to create product", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(product)
}

// select all product
func GetProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := config.DB.Query("SELECT id,name,price, created_at FROM products")

	if err != nil {
		http.Error(w, "failed to fetch products", http.StatusInternalServerError)
		return

	}

	defer rows.Close()

	var products []models.Product

	for rows.Next() {
		var p models.Product
		rows.Scan(&p.ID, &p.Name, &p.Price, &p.CreatedAt)
		products = append(products, p)
	}

	json.NewEncoder(w).Encode(products)

}

// GetProduct handles GET /products?id=1
func GetProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := r.URL.Query().Get("id")

	var product models.Product

	query := `SELECT id, name, price, created_at FROM products WHERE id=$1`
	err := config.DB.QueryRow(query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Price,
		&product.CreatedAt,
	)

	if err != nil {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(product)
}

// UpdateProduct handles PUT /products?id=1
func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := r.URL.Query().Get("id")

	var product models.Product
	json.NewDecoder(r.Body).Decode(&product)

	query := `UPDATE products SET name=$1, price=$2 WHERE id=$3`
	_, err := config.DB.Exec(query, product.Name, product.Price, id)
	if err != nil {
		http.Error(w, "Failed to update product", http.StatusInternalServerError)
		return
	}

	product.ID = 0
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Product updated successfully",
	})
}

// DeleteProduct handles DELETE /products?id=1
func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	query := `DELETE FROM products WHERE id=$1`
	_, err := config.DB.Exec(query, id)
	if err != nil {
		http.Error(w, "Failed to delete product", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Product deleted successfully",
	})
}
