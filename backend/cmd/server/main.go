package main

import (
	"log"
	"os"

	"crossborder/backend/internal/api"
	"crossborder/backend/internal/fx"
	"crossborder/backend/internal/ledger"
	"crossborder/backend/internal/storage"
)

func main() {
	store := storage.NewMemoryStore()
	fxEngine := fx.NewEngine()
	service := ledger.NewService(store, fxEngine)
	service.SeedDemoData()

	router := api.NewRouter(service)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("server listening on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
