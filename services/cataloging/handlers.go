package main

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	store *Store
}

// NewHandler creates a new handler with the given store
func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

// ListProducts handles GET /products
func (h *Handler) ListProducts(c echo.Context) error {
	search := c.QueryParam("search")
	products := h.store.List(search)
	return c.JSON(http.StatusOK, products)
}

// GetProduct handles GET /products/:id
func (h *Handler) GetProduct(c echo.Context) error {
	id := c.Param("id")
	product, found := h.store.Get(id)
	if !found {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Product not found",
		})
	}
	return c.JSON(http.StatusOK, product)
}

// CreateProduct handles POST /products
func (h *Handler) CreateProduct(c echo.Context) error {
	var input ProductInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// Validate required fields
	if input.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Name is required",
		})
	}
	if input.Price <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Price must be greater than 0",
		})
	}

	product := Product{
		ID:          uuid.New().String(),
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
	}

	h.store.Create(product)
	return c.JSON(http.StatusCreated, product)
}

