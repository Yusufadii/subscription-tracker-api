# SubscriptionTracker

Simple Go REST API for tracking subscriptions/transactions by category, with JWT auth.

## Features

- User register/login/logout (JWT)
- Token blacklist on logout
- Category CRUD (scoped to user)
- Transaction CRUD (scoped to user)
- Transaction summary (`total_income`, `total_expense`, `balance`)
- Filter transactions by `type` query param

## Tech Stack

- Go (`go.mod`: 1.26.1)
- Gin
- GORM + PostgreSQL (`pgx` driver)
- JWT (`golang-jwt/jwt/v5`)
- bcrypt
- Docker Compose (Postgres)

## Project Structure

```text
.
├── cmd/api/main.go
├── internal/
│   ├── config/
│   ├── handler/
│   ├── middleware/
│   ├── model/
│   ├── repository/
│   └── service/
├── bruno/                # Bruno API collection
├── docker-compose.yml
├── go.mod
└── go.sum
```

## Getting Started

### Prerequisites

- Go installed (match project/module requirement)
- Docker + Docker Compose (for local Postgres)

### 1. Clone

```bash
git clone <your-repo-url>
cd SubscriptionTracker
```

### 2. Environment variables

Create `.env` in project root:

```env
DB_HOST=localhost
DB_PORT=5432
DB_NAME=subscription_tracker
DB_USER=admin
DB_PASSWORD=password
JWT_SECRET=your_secret_here
```

### 3. Start Postgres

```bash
docker compose up -d
```

### 4. Run API

```bash
go mod download
go run ./cmd/api
```

API runs at `http://localhost:8080`.

## API Endpoints

### Auth

| Method | Path | Auth | Description |
|---|---|---:|---|
| POST | `/api/auth/register` | No | Register user (`name`, `email`, `password`) |
| POST | `/api/auth/login` | No | Login, returns JWT token |
| POST | `/api/auth/logout` | Bearer | Logout, blacklist token |

### Protected (`Authorization: Bearer <token>`)

| Method | Path | Description |
|---|---|---|
| POST | `/api/categories` | Create category |
| GET | `/api/categories` | List categories |
| DELETE | `/api/categories/:id` | Delete category |
| POST | `/api/transactions` | Create transaction |
| GET | `/api/transactions` | List transactions (`?type=` optional) |
| GET | `/api/transactions/:id` | Get transaction by ID |
| PUT | `/api/transactions/:id` | Update transaction |
| DELETE | `/api/transactions/:id` | Delete transaction |
| GET | `/api/summary` | Get income/expense/balance summary |

## Notes

- Protected routes require `Authorization: Bearer <token>`.
- Bruno collection included in `bruno/`.
- DB schema/migrations not auto-detected in code scan; ensure required tables exist before running.
