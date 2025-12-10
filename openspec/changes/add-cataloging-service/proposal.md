# Change: Add Cataloging Service

## Why

The e-commerce platform needs a product catalog to allow customers to browse products and administrators to manage the catalog. This is a foundational service for the entire platform.

## What Changes

- Add new Go microservice `cataloging` on port 9002
- Implement REST API endpoints:
  - `GET /products` - List all products with optional search
  - `GET /products/{id}` - Get product details
  - `POST /products` - Create a new product
- In-memory storage for products (no persistence)
- CORS enabled for frontend access

## Impact

- Affected specs: `cataloging` (new capability)
- Affected code: `services/cataloging/` (new service)
- Dependencies: None (first service to implement)
