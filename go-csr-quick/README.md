# go-csr-quick

Minimal Go Controller-Service-Repository practice app using SQLite.

## What this project contains
- `main.go` — complete app (controller + service + repository)
- `go-csr-quick.postman_collection.json` — importable API collection
- `go.mod` / `go.sum` — Go module dependencies

## Run
```bash
go mod tidy
go run .
```

Server: http://localhost:8083

## API
- `GET /health`
- `POST /tasks`
- `GET /tasks`
- `PATCH /tasks/{id}/done`

## Quick test
```bash
curl http://localhost:8083/health
curl -X POST http://localhost:8083/tasks -H 'Content-Type: application/json' -d '{"title":"practice db csr"}'
curl http://localhost:8083/tasks
curl -X PATCH http://localhost:8083/tasks/1/done
```
