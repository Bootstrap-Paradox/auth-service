# Auth Service (OSS)

Production-grade authentication microservice built with Go, exposing a dual-transport layer (**HTTPS** via `chi` and **gRPC** via Protocol Buffers) backed by a Dockerized PostgreSQL database.

## Tech Stack

- **Language:** Go
- **HTTP/HTTPS Router:** [`chi`](https://github.com/go-chi/chi)
- **Internal RPC:** gRPC + Protocol Buffers
- **Database:** PostgreSQL 17 (Docker)
- **Data Access:** [`pgx/v5`](https://github.com/jackc/pgx) + [`sqlc`](https://sqlc.dev/) (type-safe SQL code generation)
- **Migrations:** [`golang-migrate`](https://github.com/golang-migrate/migrate)
- **Security:** Argon2id password hashing, asymmetric JWT access tokens, and session-bound refresh token rotation

---

## Project Structure

```text
auth-service/
├── cmd/
│   └── api/
│       └── main.go              # Entry point: dependency wiring & dual-server startup
├── db/
│   ├── migrations/              # SQL schema migrations (golang-migrate)
│   └── queries/                 # Raw SQL queries for sqlc
├── internal/
│   ├── config/                  # Environment variable loading & validation
│   ├── repository/              # sqlc-generated type-safe database layer
│   ├── service/                 # Core auth business logic (transport-agnostic)
│   └── transport/
│       ├── http/                # chi router, HTTPS handlers, DTOs, middleware
│       └── grpc/                # gRPC server implementation & interceptors
├── proto/
│   └── auth/
│       └── v1/
│           └── auth.proto       # Protobuf service contract
├── gen/                         # Generated Go gRPC/Protobuf stubs
├── docker-compose.yml           # Local Postgres container with healthchecks
├── Dockerfile                   # Multi-stage production container build
├── sqlc.yaml                    # sqlc configuration
├── Makefile                     # Common dev commands
└── go.mod                       # Go module dependencies
```
