# Change: Add Paying Service

## Why

The e-commerce platform needs payment processing to complete orders. For workshop simplicity, payments always succeed.

## What Changes

- Add new Go microservice `paying` on port 9004
- Implement REST API endpoint:
  - `POST /payments` - Process a payment (always succeeds)
- In-memory storage for payment records
- CORS enabled for frontend access

## Impact

- Affected specs: `paying` (new capability)
- Affected code: `services/paying/` (new service)
- Dependencies: Ordering (orderId)

