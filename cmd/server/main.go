package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/xistey/ecommerce-api/internal/db"
	"github.com/xistey/ecommerce-api/internal/handlers"
)

func main() {
	if err := db.Init(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	port := os.Getenv("PORT")
	if port == "" {
		port = "3003"
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("E-commerce API running on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, handlers.Router()); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
