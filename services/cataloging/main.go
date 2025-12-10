package main

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/cors"
)

func main() {
	// Initialize store and handler
	store := NewStore()
	handler := NewHandler(store)

	// Create Echo instance
	e := echo.New()
	e.HideBanner = true

	// CORS middleware
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})
	e.Use(echo.WrapMiddleware(corsHandler.Handler))

	// Logger middleware
	e.Use(middleware.Logger())

	// Routes
	e.GET("/products", handler.ListProducts)
	e.GET("/products/:id", handler.GetProduct)
	e.POST("/products", handler.CreateProduct)

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Start server
	log.Println("🚀 Cataloging service starting on :9002")
	if err := e.Start(":9002"); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v", err)
	}
}

