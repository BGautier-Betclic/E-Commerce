package main

import (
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

// ProcessPayment handles POST /payments
func (h *Handler) ProcessPayment(c echo.Context) error {
	var input PaymentInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// Validate required fields
	if input.OrderID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "orderId is required",
		})
	}
	if input.Amount <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "amount must be greater than 0",
		})
	}

	// Default currency
	if input.Currency == "" {
		input.Currency = "EUR"
	}

	// Create payment (always succeeds for workshop)
	payment := Payment{
		ID:            uuid.New().String(),
		OrderID:       input.OrderID,
		Amount:        input.Amount,
		Currency:      input.Currency,
		PaymentMethod: input.PaymentMethod,
		Status:        PaymentStatusSuccess,
		CreatedAt:     time.Now(),
	}

	h.store.Create(payment)
	return c.JSON(http.StatusCreated, payment)
}

// GetPayment handles GET /payments/:id
func (h *Handler) GetPayment(c echo.Context) error {
	id := c.Param("id")
	payment, found := h.store.Get(id)
	if !found {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Payment not found",
		})
	}
	return c.JSON(http.StatusOK, payment)
}

