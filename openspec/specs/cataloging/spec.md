# cataloging Specification

## Purpose
TBD - created by archiving change add-cataloging-service. Update Purpose after archive.
## Requirements
### Requirement: List Products

The system SHALL provide an endpoint to list all products in the catalog.
The endpoint SHALL support optional search filtering by product name.

#### Scenario: List all products

- **WHEN** GET /products is called without parameters
- **THEN** return HTTP 200 with an array of all products

#### Scenario: Search products by name

- **WHEN** GET /products?search=keyword is called
- **THEN** return HTTP 200 with products matching the search term (case-insensitive)

#### Scenario: Empty catalog

- **WHEN** GET /products is called and no products exist
- **THEN** return HTTP 200 with an empty array

---

### Requirement: Get Product Details

The system SHALL provide an endpoint to retrieve a single product by its ID.

#### Scenario: Get existing product

- **WHEN** GET /products/{id} is called with a valid product ID
- **THEN** return HTTP 200 with the product details

#### Scenario: Get non-existing product

- **WHEN** GET /products/{id} is called with an unknown ID
- **THEN** return HTTP 404 Not Found

---

### Requirement: Create Product

The system SHALL provide an endpoint to add a new product to the catalog.
The product SHALL be assigned a unique UUID upon creation.

#### Scenario: Create product with valid data

- **WHEN** POST /products is called with name and price
- **THEN** return HTTP 201 with the created product including its generated ID

#### Scenario: Create product with missing required fields

- **WHEN** POST /products is called without name or price
- **THEN** return HTTP 400 Bad Request

---

### Requirement: In-Memory Storage

The system SHALL store all products in memory.
Data SHALL NOT persist across service restarts.

#### Scenario: Data isolation

- **WHEN** the service restarts
- **THEN** all previously created products are lost

