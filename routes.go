package routes

import (
	"net/http"

	"ecommerce-api/handlers"
	"ecommerce-api/middleware"
)

func RegisterRoutes() {
	http.HandleFunc("/health", handlers.HealthHandler)

	protectedProducts := middleware.JWTAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.CreateProduct(w, r)
		case http.MethodGet:
			if r.URL.Query().Get("id") != "" {
				handlers.GetProduct(w, r)
			} else {
				handlers.GetProducts(w, r)
			}
		case http.MethodPut:
			handlers.UpdateProduct(w, r)
		case http.MethodDelete:
			handlers.DeleteProduct(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.Handle("/products", protectedProducts)

}
