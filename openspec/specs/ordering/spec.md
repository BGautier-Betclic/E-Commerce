# ordering Specification

## Purpose
TBD - created by archiving change add-ordering-service. Update Purpose after archive.
## Requirements
### Requirement: Create Order

The system SHALL provide an endpoint to create a new order.
The order SHALL be assigned a unique UUID upon creation.
The order SHALL be created with status CREATED.
The order SHALL record the creation timestamp.

#### Scenario: Create order with valid data

- **WHEN** POST /orders is called with userId, items, and totalAmount
- **THEN** return HTTP 201 with the created order including id, status=CREATED, and createdAt

#### Scenario: Create order with missing userId

- **WHEN** POST /orders is called without userId
- **THEN** return HTTP 400 Bad Request

#### Scenario: Create order with empty items

- **WHEN** POST /orders is called with empty items array
- **THEN** return HTTP 400 Bad Request

---

### Requirement: List User Orders

The system SHALL provide an endpoint to list all orders for a specific user.
Orders SHALL be returned in reverse chronological order (newest first).

#### Scenario: List orders for user with orders

- **WHEN** GET /orders?userId={userId} is called
- **THEN** return HTTP 200 with an array of orders for that user

#### Scenario: List orders for user with no orders

- **WHEN** GET /orders?userId={userId} is called for a user with no orders
- **THEN** return HTTP 200 with an empty array

#### Scenario: List orders without userId

- **WHEN** GET /orders is called without userId parameter
- **THEN** return HTTP 200 with all orders (admin view)

---

### Requirement: Get Order Details

The system SHALL provide an endpoint to retrieve a single order by its ID.

#### Scenario: Get existing order

- **WHEN** GET /orders/{id} is called with a valid order ID
- **THEN** return HTTP 200 with the complete order details

#### Scenario: Get non-existing order

- **WHEN** GET /orders/{id} is called with an unknown ID
- **THEN** return HTTP 404 Not Found

---

### Requirement: Update Order Status

The system SHALL provide an endpoint to update the status of an order.
Valid statuses SHALL be: CREATED, PAID, PREPARING, SHIPPED, DELIVERED, CANCELLED.

#### Scenario: Update status successfully

- **WHEN** PUT /orders/{id}/status is called with a valid status
- **THEN** return HTTP 200 with the updated order

#### Scenario: Update status of non-existing order

- **WHEN** PUT /orders/{id}/status is called with an unknown order ID
- **THEN** return HTTP 404 Not Found

#### Scenario: Update with invalid status

- **WHEN** PUT /orders/{id}/status is called with an invalid status value
- **THEN** return HTTP 400 Bad Request

---

### Requirement: In-Memory Storage

The system SHALL store all orders in memory.
Data SHALL NOT persist across service restarts.

#### Scenario: Data isolation

- **WHEN** the service restarts
- **THEN** all previously created orders are lost

