package main

import (
	"errors"
	"sort"
	"sync"
)

var (
	ErrOrderNotFound = errors.New("order not found")
)

// Store holds the in-memory order database
type Store struct {
	orders sync.Map
}

// NewStore creates a new empty store
func NewStore() *Store {
	return &Store{}
}

// Create adds a new order to the store
func (s *Store) Create(order Order) {
	s.orders.Store(order.ID, order)
}

// Get retrieves an order by ID
func (s *Store) Get(id string) (Order, error) {
	value, ok := s.orders.Load(id)
	if !ok {
		return Order{}, ErrOrderNotFound
	}
	return value.(Order), nil
}

// Update updates an existing order
func (s *Store) Update(order Order) error {
	if _, ok := s.orders.Load(order.ID); !ok {
		return ErrOrderNotFound
	}
	s.orders.Store(order.ID, order)
	return nil
}

// ListByUser returns all orders for a specific user (newest first)
func (s *Store) ListByUser(userID string) []Order {
	var result []Order

	s.orders.Range(func(key, value interface{}) bool {
		order := value.(Order)
		if userID == "" || order.UserID == userID {
			result = append(result, order)
		}
		return true
	})

	// Sort by createdAt descending (newest first)
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})

	if result == nil {
		return []Order{}
	}
	return result
}

