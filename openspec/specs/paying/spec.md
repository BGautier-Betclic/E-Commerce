# paying Specification

## Purpose
TBD - created by archiving change add-paying-service. Update Purpose after archive.
## Requirements
### Requirement: Process Payment

The system SHALL provide an endpoint to process payments.
The payment SHALL always succeed (workshop simplification).
The payment SHALL be assigned a unique UUID.

#### Scenario: Process payment successfully

- **WHEN** POST /payments is called with orderId, amount, and paymentMethod
- **THEN** return HTTP 201 with payment confirmation including id and status=SUCCESS

#### Scenario: Process payment with missing orderId

- **WHEN** POST /payments is called without orderId
- **THEN** return HTTP 400 Bad Request

---

### Requirement: In-Memory Storage

The system SHALL store all payments in memory.
Data SHALL NOT persist across service restarts.

#### Scenario: Data isolation

- **WHEN** the service restarts
- **THEN** all previously recorded payments are lost

