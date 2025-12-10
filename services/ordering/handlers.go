package main

import (
	"errors"
	"net/http"
	"time"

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

// CreateOrder handles POST /orders
func (h *Handler) CreateOrder(c echo.Context) error {
	var input OrderInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// Validate required fields
	if input.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "userId is required",
		})
	}
	if len(input.Items) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "items cannot be empty",
		})
	}

	order := Order{
		ID:          uuid.New().String(),
		UserID:      input.UserID,
		Items:       input.Items,
		TotalAmount: input.TotalAmount,
		Status:      StatusCreated,
		CreatedAt:   time.Now(),
	}

	h.store.Create(order)
	return c.JSON(http.StatusCreated, order)
}

// ListOrders handles GET /orders
func (h *Handler) ListOrders(c echo.Context) error {
	userID := c.QueryParam("userId")
	orders := h.store.ListByUser(userID)
	return c.JSON(http.StatusOK, orders)
}

// GetOrder handles GET /orders/:id
func (h *Handler) GetOrder(c echo.Context) error {
	id := c.Param("id")

	order, err := h.store.Get(id)
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "Order not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to get order",
		})
	}

	return c.JSON(http.StatusOK, order)
}

// UpdateOrderStatus handles PUT /orders/:id/status
func (h *Handler) UpdateOrderStatus(c echo.Context) error {
	id := c.Param("id")

	var input StatusUpdate
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// Validate status
	if !IsValidStatus(input.Status) {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error":         "Invalid status",
			"validStatuses": "CREATED, ORDERED, PAID, PREPARING, SHIPPED, DELIVERED, CANCELLED",
		})
	}

	// Get existing order
	order, err := h.store.Get(id)
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "Order not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to get order",
		})
	}

	// Update status
	order.Status = input.Status
	if err := h.store.Update(order); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to update order",
		})
	}

	return c.JSON(http.StatusOK, order)
}

