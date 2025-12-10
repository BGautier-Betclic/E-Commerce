package main

import (
	"errors"
	"sync"
)

var (
	ErrUserNotFound   = errors.New("user not found")
	ErrEmailExists    = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// Store holds the in-memory user database
type Store struct {
	users    sync.Map
	byEmail  sync.Map // email -> userID index
}

// NewStore creates a new empty store
func NewStore() *Store {
	return &Store{}
}

// Create adds a new user to the store
func (s *Store) Create(user User) error {
	// Check if email already exists
	if _, exists := s.byEmail.Load(user.Email); exists {
		return ErrEmailExists
	}
	
	s.users.Store(user.ID, user)
	s.byEmail.Store(user.Email, user.ID)
	return nil
}

// Get retrieves a user by ID
func (s *Store) Get(id string) (User, error) {
	value, ok := s.users.Load(id)
	if !ok {
		return User{}, ErrUserNotFound
	}
	return value.(User), nil
}

// GetByEmail retrieves a user by email
func (s *Store) GetByEmail(email string) (User, error) {
	userID, ok := s.byEmail.Load(email)
	if !ok {
		return User{}, ErrUserNotFound
	}
	return s.Get(userID.(string))
}

// Authenticate checks email/password and returns the user
func (s *Store) Authenticate(email, password string) (User, error) {
	user, err := s.GetByEmail(email)
	if err != nil {
		return User{}, ErrInvalidCredentials
	}
	
	if user.Password != password {
		return User{}, ErrInvalidCredentials
	}
	
	return user, nil
}

