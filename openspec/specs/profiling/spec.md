# profiling Specification

## Purpose
TBD - created by archiving change add-profiling-service. Update Purpose after archive.
## Requirements
### Requirement: Create User

The system SHALL provide an endpoint to register a new user.
The user SHALL be assigned a unique UUID upon creation.
The system SHALL NOT return the password in the response.

#### Scenario: Create user with valid data

- **WHEN** POST /users is called with email, password, firstName, lastName
- **THEN** return HTTP 201 with the created user (without password)

#### Scenario: Create user with missing email

- **WHEN** POST /users is called without email
- **THEN** return HTTP 400 Bad Request

#### Scenario: Create user with existing email

- **WHEN** POST /users is called with an email already registered
- **THEN** return HTTP 409 Conflict

---

### Requirement: Login User

The system SHALL provide an endpoint to authenticate a user by email and password.
The system SHALL return the user profile upon successful authentication.

#### Scenario: Login with valid credentials

- **WHEN** POST /login is called with valid email and password
- **THEN** return HTTP 200 with the user profile

#### Scenario: Login with invalid email

- **WHEN** POST /login is called with unknown email
- **THEN** return HTTP 401 Unauthorized

#### Scenario: Login with wrong password

- **WHEN** POST /login is called with valid email but wrong password
- **THEN** return HTTP 401 Unauthorized

---

### Requirement: Get User Profile

The system SHALL provide an endpoint to retrieve a user profile by ID.

#### Scenario: Get existing user

- **WHEN** GET /users/{id} is called with a valid user ID
- **THEN** return HTTP 200 with the user profile (without password)

#### Scenario: Get non-existing user

- **WHEN** GET /users/{id} is called with an unknown ID
- **THEN** return HTTP 404 Not Found

---

### Requirement: In-Memory Storage

The system SHALL store all users in memory.
Data SHALL NOT persist across service restarts.

#### Scenario: Data isolation

- **WHEN** the service restarts
- **THEN** all previously created users are lost

