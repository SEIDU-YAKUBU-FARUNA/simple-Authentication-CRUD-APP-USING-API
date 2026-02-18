package main

import (
	"fmt"
	"net/http"

	"ecommerce-api/config"
	"ecommerce-api/middleware"
	"ecommerce-api/routes"
)

func main() {
	// Connect to DB
	config.ConnectDB()

	// Register routes
	routes.RegisterRoutes()

	// Wrap default mux with logger middleware
	loggedRouter := middleware.Logger(http.DefaultServeMux)

	fmt.Println("Server running on http://localhost:8080")

	http.ListenAndServe(":8080", loggedRouter)
}
