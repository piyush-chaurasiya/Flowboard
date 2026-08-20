# Flowboard API

A full-stack task-management web app and REST API, built in Go. It lets users register, log in, and manage private tasks with status and priority tracking from the browser.

## Why this project

This project demonstrates core Go backend skills: HTTP routing, JSON APIs, middleware, concurrency-safe state with `sync.RWMutex`, authentication flow, validation, error handling, and automated tests. It intentionally uses only Go's standard library so it is easy to run and study.

## Run locally

Install Go 1.22+ from [go.dev/dl](https://go.dev/dl), then run:

```bash
go test ./...
go run .
```

The server starts at `http://localhost:8080`. Open that URL to use the app: create an account, then add, edit, and delete tasks in the dashboard.

Or run it in Docker:

```bash
docker build -t flowboard-api .
docker run --rm -p 8080:8080 flowboard-api
```

## API endpoints

| Method | Path | Description |
| --- | --- | --- |
| GET | `/health` | Health check |
| POST | `/api/v1/auth/register` | Create an account |
| POST | `/api/v1/auth/login` | Log in and receive a bearer token |
| GET | `/api/v1/tasks` | List the logged-in user's tasks |
| POST | `/api/v1/tasks` | Create a task |
| GET/PATCH/DELETE | `/api/v1/tasks/{id}` | Read, update, or delete one task |

## Try it

```bash
# Register (copy `token` from the response)
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"name":"Asha","email":"asha@example.com","password":"safe-pass-123"}'

# Create a task
curl -X POST http://localhost:8080/api/v1/tasks \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer YOUR_TOKEN' \
  -d '{"title":"Build the dashboard","details":"Add task analytics","priority":"high"}'
```

## Technical notes and next steps

Data is stored in memory, so it resets when the server restarts. The next practical upgrade is a PostgreSQL repository, plus `bcrypt` password hashing and expiring JWT sessions. These are deliberately identified improvements you can discuss in an interview.

## Resume bullet

> Built **Flowboard API**, a Go REST backend for authenticated task management, using Go's `net/http`, concurrency-safe in-memory data handling, request validation, RESTful CRUD endpoints, bearer-token middleware, and automated unit tests.
