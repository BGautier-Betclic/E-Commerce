package main

import "time"

// OrderItem represents a single item in an order
type OrderItem struct {
	ProductID string  `json:"productId"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

// OrderInput represents the data required to create an order
type OrderInput struct {
	UserID      string      `json:"userId"`
	Items       []OrderItem `json:"items"`
	TotalAmount float64     `json:"totalAmount"`
}

// StatusUpdate represents a status change request
type StatusUpdate struct {
	Status string `json:"status"`
}

// Order represents a complete order
type Order struct {
	ID          string      `json:"id"`
	UserID      string      `json:"userId"`
	Items       []OrderItem `json:"items"`
	TotalAmount float64     `json:"totalAmount"`
	Status      string      `json:"status"`
	CreatedAt   time.Time   `json:"createdAt"`
}

// Valid order statuses
const (
	StatusCreated    = "CREATED"
	StatusOrdered    = "ORDERED"
	StatusPaid       = "PAID"
	StatusPreparing  = "PREPARING"
	StatusShipped    = "SHIPPED"
	StatusDelivered  = "DELIVERED"
	StatusCancelled  = "CANCELLED"
)

// ValidStatuses returns all valid status values
func ValidStatuses() []string {
	return []string{StatusCreated, StatusOrdered, StatusPaid, StatusPreparing, StatusShipped, StatusDelivered, StatusCancelled}
}

// IsValidStatus checks if a status is valid
func IsValidStatus(status string) bool {
	for _, s := range ValidStatuses() {
		if s == status {
			return true
		}
	}
	return false
}

