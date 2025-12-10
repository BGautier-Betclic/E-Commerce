package main

import (
	"strings"
	"sync"
)

// Store holds the in-memory product catalog
type Store struct {
	products sync.Map
}

// NewStore creates a new empty store
func NewStore() *Store {
	return &Store{}
}

// Create adds a new product to the store
func (s *Store) Create(product Product) {
	s.products.Store(product.ID, product)
}

// Get retrieves a product by ID
func (s *Store) Get(id string) (Product, bool) {
	value, ok := s.products.Load(id)
	if !ok {
		return Product{}, false
	}
	return value.(Product), true
}

// List returns all products, optionally filtered by search term
func (s *Store) List(search string) []Product {
	var result []Product
	searchLower := strings.ToLower(search)

	s.products.Range(func(key, value interface{}) bool {
		product := value.(Product)
		if search == "" || strings.Contains(strings.ToLower(product.Name), searchLower) {
			result = append(result, product)
		}
		return true
	})

	if result == nil {
		return []Product{}
	}
	return result
}

