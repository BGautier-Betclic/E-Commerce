package main

import (
	"errors"
	"sync"
)

var (
	ErrShipmentNotFound = errors.New("shipment not found")
)

// Store holds the in-memory shipment database
type Store struct {
	shipments sync.Map
	byOrder   sync.Map // orderId -> shipmentId index
}

// NewStore creates a new empty store
func NewStore() *Store {
	return &Store{}
}

// Create adds a new shipment to the store
func (s *Store) Create(shipment Shipment) {
	s.shipments.Store(shipment.ID, shipment)
	s.byOrder.Store(shipment.OrderID, shipment.ID)
}

// Get retrieves a shipment by ID
func (s *Store) Get(id string) (Shipment, error) {
	value, ok := s.shipments.Load(id)
	if !ok {
		return Shipment{}, ErrShipmentNotFound
	}
	return value.(Shipment), nil
}

// GetByOrder retrieves a shipment by order ID
func (s *Store) GetByOrder(orderID string) (Shipment, error) {
	shipmentID, ok := s.byOrder.Load(orderID)
	if !ok {
		return Shipment{}, ErrShipmentNotFound
	}
	return s.Get(shipmentID.(string))
}

// Update updates an existing shipment
func (s *Store) Update(shipment Shipment) error {
	if _, ok := s.shipments.Load(shipment.ID); !ok {
		return ErrShipmentNotFound
	}
	s.shipments.Store(shipment.ID, shipment)
	return nil
}

// List returns all shipments
func (s *Store) List() []Shipment {
	var result []Shipment
	s.shipments.Range(func(key, value interface{}) bool {
		result = append(result, value.(Shipment))
		return true
	})
	if result == nil {
		return []Shipment{}
	}
	return result
}

