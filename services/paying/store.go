package main

import "sync"

// Store holds the in-memory payment database
type Store struct {
	payments sync.Map
}

// NewStore creates a new empty store
func NewStore() *Store {
	return &Store{}
}

// Create adds a new payment to the store
func (s *Store) Create(payment Payment) {
	s.payments.Store(payment.ID, payment)
}

// Get retrieves a payment by ID
func (s *Store) Get(id string) (Payment, bool) {
	value, ok := s.payments.Load(id)
	if !ok {
		return Payment{}, false
	}
	return value.(Payment), true
}

