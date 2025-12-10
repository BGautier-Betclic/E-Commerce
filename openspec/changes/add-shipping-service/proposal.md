# Change: Add Shipping Service

## Why

The e-commerce platform needs shipment management to track deliveries from preparation to delivery.

## What Changes

- Add new Go microservice `shipping` on port 9005
- Implement REST API endpoints:
  - `POST /shipments` - Create a shipment for an order
  - `PUT /shipments/{id}/status` - Update shipment status
  - `GET /shipments/{id}` - Get shipment details
  - `GET /shipments?orderId=` - Get shipment by order
- In-memory storage for shipments
- CORS enabled for frontend access

## Impact

- Affected specs: `shipping` (new capability)
- Affected code: `services/shipping/` (new service)
- Dependencies: Ordering (orderId)

