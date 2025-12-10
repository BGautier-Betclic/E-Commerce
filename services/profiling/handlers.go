package main

import (
	"errors"
	"net/http"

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

// CreateUser handles POST /users
func (h *Handler) CreateUser(c echo.Context) error {
	var input UserInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// Validate required fields
	if input.Email == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Email is required",
		})
	}
	if input.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Password is required",
		})
	}

	user := User{
		ID:        uuid.New().String(),
		Email:     input.Email,
		Password:  input.Password,
		FirstName: input.FirstName,
		LastName:  input.LastName,
	}

	if err := h.store.Create(user); err != nil {
		if errors.Is(err, ErrEmailExists) {
			return c.JSON(http.StatusConflict, map[string]string{
				"error": "Email already exists",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to create user",
		})
	}

	return c.JSON(http.StatusCreated, user)
}

// Login handles POST /login
func (h *Handler) Login(c echo.Context) error {
	var input LoginInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	user, err := h.store.Authenticate(input.Email, input.Password)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Invalid email or password",
		})
	}

	return c.JSON(http.StatusOK, user)
}

// GetUser handles GET /users/:id
func (h *Handler) GetUser(c echo.Context) error {
	id := c.Param("id")
	
	user, err := h.store.Get(id)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "User not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to get user",
		})
	}

	return c.JSON(http.StatusOK, user)
}

