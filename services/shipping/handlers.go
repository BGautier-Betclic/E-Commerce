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

// CreateShipment handles POST /shipments
func (h *Handler) CreateShipment(c echo.Context) error {
	var input ShipmentInput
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

	shipment := Shipment{
		ID:        uuid.New().String(),
		OrderID:   input.OrderID,
		Address:   input.Address,
		Status:    StatusPreparing,
		CreatedAt: time.Now(),
	}

	h.store.Create(shipment)
	return c.JSON(http.StatusCreated, shipment)
}

// GetShipment handles GET /shipments/:id
func (h *Handler) GetShipment(c echo.Context) error {
	id := c.Param("id")

	shipment, err := h.store.Get(id)
	if err != nil {
		if errors.Is(err, ErrShipmentNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "Shipment not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to get shipment",
		})
	}

	return c.JSON(http.StatusOK, shipment)
}

// ListShipments handles GET /shipments
func (h *Handler) ListShipments(c echo.Context) error {
	orderID := c.QueryParam("orderId")

	if orderID != "" {
		shipment, err := h.store.GetByOrder(orderID)
		if err != nil {
			if errors.Is(err, ErrShipmentNotFound) {
				return c.JSON(http.StatusOK, []Shipment{})
			}
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "Failed to get shipment",
			})
		}
		return c.JSON(http.StatusOK, []Shipment{shipment})
	}

	return c.JSON(http.StatusOK, h.store.List())
}

// UpdateShipmentStatus handles PUT /shipments/:id/status
func (h *Handler) UpdateShipmentStatus(c echo.Context) error {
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
			"validStatuses": "PREPARING, SHIPPED, DELIVERED, RETURNED",
		})
	}

	// Get existing shipment
	shipment, err := h.store.Get(id)
	if err != nil {
		if errors.Is(err, ErrShipmentNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "Shipment not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to get shipment",
		})
	}

	// Update status
	shipment.Status = input.Status
	if err := h.store.Update(shipment); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to update shipment",
		})
	}

	return c.JSON(http.StatusOK, shipment)
}

