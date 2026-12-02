package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"pr5-incident-tracker/database"
	"pr5-incident-tracker/handler"
)

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	db, err := database.Connect(database.Config{
		Host:     getenv("DB_HOST", "localhost"),
		Port:     getenv("DB_PORT", "5432"),
		User:     getenv("DB_USER", "postgres"),
		Password: getenv("DB_PASSWORD", "postgres"),
		DBName:   getenv("DB_NAME", "postgres"),
		SSLMode:  getenv("DB_SSLMODE", "disable"),
	})
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	r := gin.Default()
	incidents := handler.NewIncidentHandler(db)

	v1 := r.Group("/api/v1")
	{
		v1.POST("/incidents", incidents.Create)
		v1.GET("/incidents", incidents.List)
	}

	addr := getenv("APP_ADDR", ":8080")
	log.Printf("[СЕРВЕР] Сервіс успішно запущено на http://localhost%s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
