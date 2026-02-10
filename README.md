# Inventory System Backend

Backend for a lightweight Inventory Management System (IMS).  
Built with **Go**, following **Clean Architecture** principles, with **authentication** and caching support.

## Features
- CRUD operations for product nomenclature
- Barcode scanning (client sends barcode as a string)
- Authentication for users
- Server provides inventory data; client generates Excel reports
- Planned: stock balance calculation and inventory audit workflows
- In-memory caching using **Ristretto**
- HTTP routing with **Chi**
- PostgreSQL integration via **pgx**

## Tech Stack
- **Go** — core language
- **Chi** — lightweight HTTP router
- **pgx** — PostgreSQL driver
- **Ristretto** — high-performance caching
- **Clean Architecture** — modular, maintainable design
- **JWT / Auth middleware** — secure endpoints

## Getting Started

### Prerequisites
- Go 1.21+
- PostgreSQL 15+
- Make sure to set up your `.env` file with DB credentials and JWT secret

### Run Locally
```bash
git clone https://github.com/LemeshkinIvan/inventory-system-backend.git
cd inventory-system-backend
go mod tidy
go run ./cmd/server
```

## Layers & Responsibilities

| Layer              | Description |
|-------------------|-------------|
| **API (`internal/api`)** | Handles HTTP requests, routing via Chi, and input validation. |
| **Services (`internal/services`)** | Contains business logic for auth, references, and warehouse operations. |
| **Data/Repositories (`internal/data`)** | Interfaces with PostgreSQL using `pgx`, provides CRUD operations. |
| **DTO (`internal/dto`)** | Defines structures for data transfer between layers and to the client. |
| **Common (`internal/common`)** | Middleware, error handling, helpers, logging. |
| **Storage (`internal/storage`)** | Handles file or persistent storage operations if needed. |
| **Utils (`internal/utils`)** | General-purpose utilities used across the project. |
| **Boot (`internal/boot`)** | Application startup, dependency injection, initialization logic. |
