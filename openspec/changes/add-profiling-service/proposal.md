# Change: Add Profiling Service

## Why

The e-commerce platform needs user management for authentication. Customers and admins need to create accounts and login to access the platform features.

## What Changes

- Add new Go microservice `profiling` on port 9001
- Implement REST API endpoints:
  - `POST /users` - Create a new user (registration)
  - `POST /login` - Authenticate user and return profile
  - `GET /users/{id}` - Get user profile by ID
- In-memory storage for users (no persistence)
- Simple password storage (no hashing for workshop simplicity)
- CORS enabled for frontend access

## Impact

- Affected specs: `profiling` (new capability)
- Affected code: `services/profiling/` (new service)
- Dependencies: None

