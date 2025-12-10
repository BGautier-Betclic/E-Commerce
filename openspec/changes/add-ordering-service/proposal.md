# Change: Add Ordering Service

## Why

The e-commerce platform needs order management to allow customers to place orders and track their status through the fulfillment lifecycle.

## What Changes

- Add new Go microservice `ordering` on port 9003
- Implement REST API endpoints:
  - `POST /orders` - Create a new order
  - `GET /orders?userId=` - List orders for a user
  - `GET /orders/{id}` - Get order details
  - `PUT /orders/{id}/status` - Update order status
- In-memory storage for orders (no persistence)
- Order lifecycle: CREATED → PAID → PREPARING → SHIPPED → DELIVERED (or CANCELLED)
- CORS enabled for frontend access

## Impact

- Affected specs: `ordering` (new capability)
- Affected code: `services/ordering/` (new service)
- Dependencies: Profiling (userId), Cataloging (productId)

