package main

// UserInput represents the data required to create a user
type UserInput struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

// LoginInput represents the login credentials
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// User represents a user in the system (password excluded from JSON)
type User struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Password  string `json:"-"` // Never returned in JSON
}

