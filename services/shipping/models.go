package main

import "time"

// Address represents a shipping address
type Address struct {
	Street string `json:"street"`
	City   string `json:"city"`
	Zip    string `json:"zip"`
}

// ShipmentInput represents the data required to create a shipment
type ShipmentInput struct {
	OrderID string  `json:"orderId"`
	Address Address `json:"address"`
}

// StatusUpdate represents a status change request
type StatusUpdate struct {
	Status string `json:"status"`
}

// Shipment represents a shipment
type Shipment struct {
	ID        string    `json:"id"`
	OrderID   string    `json:"orderId"`
	Address   Address   `json:"address"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

// Valid shipment statuses
const (
	StatusPreparing = "PREPARING"
	StatusShipped   = "SHIPPED"
	StatusDelivered = "DELIVERED"
	StatusReturned  = "RETURNED"
)

// ValidStatuses returns all valid status values
func ValidStatuses() []string {
	return []string{StatusPreparing, StatusShipped, StatusDelivered, StatusReturned}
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

