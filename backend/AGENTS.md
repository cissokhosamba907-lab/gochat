# AGENTS.md

## Project overview

- This repository is `gochat`; the Go application and module live in `backend/` (module `exemple.com`, Go `1.26.8`).
- It is a PostgreSQL-backed real-time chat API with JWT authentication, rooms, persisted message history, per-room WebSocket broadcasts, in-memory presence, and administrator features.
- The authoritative product brief is [backend/instructions/instruction.md](backend/instructions/instruction.md) (French). The user-facing setup and API documentation is [backend/README.md](backend/README.md).
- There are no separate frontend packages: the test client, login/register pages, API docs, and admin dashboard are served from embedded HTML in `backend/internal/testui` and `backend/internal/pages`.

## Repository map

- `.github/workflows/ci.yml`: CI runs `go vet`, race-enabled tests, Go builds, Docker Compose validation, and a Docker image build from `backend/`.
- `backend/cmd/api`: API entry point, configuration, migrations, logging, and graceful shutdown.
- `backend/cmd/migrate`: explicitly applies database migrations.
- `backend/cmd/promote`: promotes or revokes an existing user's administrator role.
- `backend/internal/app`: shared dependency wiring and HTTP routes; used by the API and integration tests.
- `backend/internal/{admin,auth,config,db,domain,httpx,message,middleware,pages,room,testui,user,ws}`: application features and layers.
- `backend/migrations`: SQL migrations embedded by `internal/db`; currently includes the initial schema and administrator flag.
- `backend/queries` and `backend/sqlc.yaml`: SQL inputs and sqlc configuration; generated Go code is checked in under `backend/internal/db`.
- `backend/Dockerfile` and `backend/docker-compose.yml`: multi-stage API image and app/PostgreSQL Compose stack.

## Stack and design

- Use Go `net/http` and `slog`, `go-chi/chi/v5`, `coder/websocket`, PostgreSQL through `pgx/v5`, `golang-migrate/v4`, `sqlc`, JWT via `golang-jwt/jwt/v5`, bcrypt, `caarlos0/env/v11`, and `golang.org/x/time/rate`.
- Keep handlers, services, repositories, and domain concerns separated. `internal/app.New` is the composition root; repositories use generated `internal/db` queries.
- `cmd/api` applies embedded migrations automatically before serving requests. Migrations are idempotent; `make migrate-up` is also available.
- Configuration is loaded from environment variables, with `.env` loaded when present (existing environment values take precedence). Never read, copy, or commit secrets from `backend/.env`; use `.env.example` for variable names and safe defaults.
- `APP_ENV=production` or `prod` selects JSON `slog`; other values use text logs. The HTTP logging middleware omits query strings so WebSocket tokens are not logged.

## Configuration

Defined in `backend/internal/config/config.go` and `backend/.env.example`:

- `APP_ENV` (default `dev`), `PORT` (default `8080`), `DATABASE_URL` (local PostgreSQL default), and `JWT_SECRET` (development default; at least 16 characters).
- Change the development JWT secret before production. Do not put credentials or live secrets in source, documentation, tests, or logs.
- Compose supplies its own database settings for the app and PostgreSQL services. The API listens on port `8080`; PostgreSQL is exposed on port `5432`.

## HTTP and UI behavior

- Public API prefix: `/api/v1`.
- `POST /api/v1/auth/register`: register with `username`, `email`, and `password`.
- `POST /api/v1/auth/login`: login by email or username; rate-limited by client IP (burst 5, refilling at 1 request/second).
- Authenticated routes: `GET/POST /api/v1/rooms`, `GET /api/v1/rooms/{id}`, and `GET /api/v1/rooms/{id}/messages?before=<RFC3339>&limit=<1-100>`. Message history is newest-first; the default page size is 50.
- `GET /api/v1/admin/dashboard` requires a valid authenticated administrator. Do not add public routes for changing roles; use `cmd/promote`.
- `GET /healthz` is the unauthenticated health check.
- `GET /ws?room_id=<id>&token=<jwt>` opens a room WebSocket. A JWT can alternatively be sent as `Authorization: Bearer <jwt>`.
- Browser pages: `/` and `/test` (interactive test client), `/login`, `/register`, `/docs`, and `/admin`.
- Rooms have no persisted membership list: any authenticated user who knows an existing room ID can join it.
- WebSocket origin checking is intentionally permissive for the demonstration client; restrict allowed origins before exposing the service to untrusted production origins.

## WebSocket and message invariants

- `Hub` protects the room map with a mutex. Each `RoomHub.run` goroutine is the sole owner of its clients map and the sole sender to or closer of each client's `send` channel.
- `readPump` persists a message before enqueuing its broadcast. `writePump` is the only socket writer and handles keepalive pings. Keep these ownership/order guarantees, `closeOnce` unregister protection, and the existing explanatory comments intact.
- Broadcast delivery is non-blocking; a slow client must not stall its room. Presence is derived from active connections in memory (deduplicated by user ID and sorted), not persisted.
- `Hub.Close` cancels the hub context and waits for room and tracked connection goroutines through its `WaitGroup`.
- Client messages may be plain text or `{"content":"..."}`; reject empty content and content over 2,000 characters. Persist before broadcast.
- Message event JSON is `{"type":"message","room_id","user_id","username","content","created_at"}`. Other server events are `user_joined`, `user_left`, `presence`, and `error`.
- Preserve domain sentinel errors and `errors.Is` mapping in `httpx`; wrap returned errors with `fmt.Errorf("...: %w", err)`. Do not add application panics (the recovery middleware is the sole panic recovery boundary).

## Authentication and administration

- JWT uses HS256, `user_id` as subject, username claim, issuer `gochat`, and a 24-hour expiry. Passwords use bcrypt.
- New users are not administrators. After migrations, run from `backend/`:
  - `go run ./cmd/promote <username-or-email>` to grant administrator access.
  - `go run ./cmd/promote --revoke <username-or-email>` to revoke it.
- The command uses the configured database and reports an error if the account does not exist. Admin status is included in the login user response.

## Development commands

Run these from `backend/`:

- `make docker-up`: start PostgreSQL and wait for its health check.
- `make run`: run the API locally; it applies migrations on startup.
- `make docker-down`: stop the Compose stack.
- `docker compose up --build`: build and run the API plus PostgreSQL in containers.
- `make build`: build `bin/api`.
- `make migrate-up`: apply migrations explicitly.
- `make sqlc`: regenerate database code; the Makefile adds `$(go env GOPATH)/bin` to `PATH`.
- `make test` or `go test ./...`: run all tests, including WebSocket integration.
- `make test-integration`: run only `internal/ws` integration tests.
- `go test -race ./...`: run all tests with the race detector (also used by CI).
- `go vet ./...`: run the CI vet check.

Docker is required for Testcontainers integration tests. The CI workflow also builds the API and migration binaries and the Docker image, and validates the Compose configuration.

## Database code generation

- Edit SQL in `backend/queries/` and schema migrations under `backend/migrations/`; regenerate checked-in code with `make sqlc` after query or schema changes.
- `backend/sqlc.yaml` uses both up migrations as schema input and generates `pgx/v5` code into `backend/internal/db`.
- Preserve its UUID and timestamp type overrides. Do not manually edit generated `*.sql.go` files; change the query/schema source and regenerate instead.

## Tests and changes

- Keep unit tests alongside their packages and the real PostgreSQL/WebSocket integration test in `backend/internal/ws/integration_test.go`.
- Hub tests use mock clients and buffered send channels. The integration test starts PostgreSQL through Testcontainers and exercises two WebSocket clients and persisted message history.
- For changes that affect routes or wiring, check `internal/app` and `internal/app/app_test.go`; for persistence changes, update SQL, migrations when needed, and generated sqlc code together.
- Follow existing formatting and error-handling patterns. Avoid unrelated changes and do not overwrite existing user work.
