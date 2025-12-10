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
	e.POST("/shipments", handler.CreateShipment)
	e.GET("/shipments", handler.ListShipments)
	e.GET("/shipments/:id", handler.GetShipment)
	e.PUT("/shipments/:id/status", handler.UpdateShipmentStatus)

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Start server
	log.Println("🚀 Shipping service starting on :9005")
	if err := e.Start(":9005"); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v", err)
	}
}

