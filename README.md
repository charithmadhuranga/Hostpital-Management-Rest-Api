## Hospital Management REST API (Fiber, SQLite, JWT, Swagger)

### Quick Start

1. Set environment (optional; sensible defaults exist)
```
APP_PORT=8080
JWT_SECRET=change-me
SQLITE_PATH=hospital.db
AUTO_MIGRATE=true
SEED_DEMO_DATA=true
TOKEN_TTL_MIN=120
```
2. Generate Swagger docs
```
$(go env GOPATH)/bin/swag init -g cmd/main.go -o docs
```
3. Run server
```
go run ./cmd
```

Open Swagger UI at: `http://localhost:8080/swagger/index.html`

### Default Admin
- email: `admin@hospital.local`
- password: `admin123`


