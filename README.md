# SecureVault API

A small HTTP API written in Go that demonstrates health checking and in-memory user data retrieval.

## Features

- Health-check endpoint
- JSON API responses
- In-memory user lookup by username
- Standard library only (no external dependencies)

## Requirements

- Go 1.27 or later

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/kritsana-1/securevault-api.git
cd securevault-api
```

### 2. Run the server

```bash
go run main.go
```

The server listens on port `8080`.

## API Endpoints

### Health check

```http
GET /health
```

Example:

```bash
curl http://localhost:8080/health
```

Response:

```json
{
  "status": "running",
  "service": "securevault-api"
}
```

### Get a user

```http
GET /user?username=<username>
```

Example:

```bash
curl "http://localhost:8080/user?username=admin"
```

Response:

```json
{
  "id": 1,
  "username": "admin",
  "balance": 1000000
}
```

If the user does not exist, the API returns `404 Not Found`.

## Available Users

| ID | Username | Balance |
|---:|----------|--------:|
| 1 | `admin` | 1000000 |
| 2 | `user` | 500 |

## Project Structure

```text
securevault-api/
├── main.go
└── go.mod
```

## Notes

- User data is stored in memory and resets whenever the server restarts.
- This project is intended as a simple Go HTTP API example.
