# shipping Specification

## Purpose
TBD - created by archiving change add-shipping-service. Update Purpose after archive.
## Requirements
### Requirement: Create Shipment

The system SHALL provide an endpoint to create a shipment for an order.
The shipment SHALL be assigned a unique UUID.
The shipment SHALL be created with status PREPARING.

#### Scenario: Create shipment with valid data

- **WHEN** POST /shipments is called with orderId and address
- **THEN** return HTTP 201 with the created shipment including id and status=PREPARING

#### Scenario: Create shipment without orderId

- **WHEN** POST /shipments is called without orderId
- **THEN** return HTTP 400 Bad Request

---

### Requirement: Update Shipment Status

The system SHALL provide an endpoint to update the status of a shipment.
Valid statuses SHALL be: PREPARING, SHIPPED, DELIVERED, RETURNED.

#### Scenario: Update status successfully

- **WHEN** PUT /shipments/{id}/status is called with a valid status
- **THEN** return HTTP 200 with the updated shipment

#### Scenario: Update non-existing shipment

- **WHEN** PUT /shipments/{id}/status is called with an unknown ID
- **THEN** return HTTP 404 Not Found

---

### Requirement: Get Shipment

The system SHALL provide an endpoint to retrieve a shipment by ID or by orderId.

#### Scenario: Get shipment by ID

- **WHEN** GET /shipments/{id} is called with a valid shipment ID
- **THEN** return HTTP 200 with shipment details

#### Scenario: Get shipment by orderId

- **WHEN** GET /shipments?orderId={orderId} is called
- **THEN** return HTTP 200 with the shipment for that order

---

### Requirement: In-Memory Storage

The system SHALL store all shipments in memory.
Data SHALL NOT persist across service restarts.

#### Scenario: Data isolation

- **WHEN** the service restarts
- **THEN** all previously created shipments are lost

