# Tasks: Add Cataloging Service

## 1. Project Setup

- [ ] 1.1 Initialize Go module (`go mod init`)
- [ ] 1.2 Add dependencies (Echo, UUID, CORS)
- [ ] 1.3 Create project structure

## 2. Core Implementation

- [ ] 2.1 Create `models.go` - Product and ProductInput structs
- [ ] 2.2 Create `store.go` - In-memory product storage with sync.Map
- [ ] 2.3 Create `handlers.go` - HTTP handlers for all endpoints
- [ ] 2.4 Create `main.go` - Server setup with Echo and CORS

## 3. Containerization

- [ ] 3.1 Create `Dockerfile` for the service
- [ ] 3.2 Update `docker-compose.yml` to include cataloging service
- [ ] 3.3 Update `traefik/dynamic.yml` for routing

## 4. Validation

- [ ] 4.1 Test endpoints manually with curl/Postman
- [ ] 4.2 Verify CORS works with frontend

