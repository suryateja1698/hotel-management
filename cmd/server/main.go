package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"hotel-management/config"
	"hotel-management/internal/db"
	"hotel-management/internal/router"
)

func main() {
	cfg := config.Load()

	if err := db.InitPostgres(cfg.DB); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	r := gin.Default()
	router.RegisterRoutes(r)

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
