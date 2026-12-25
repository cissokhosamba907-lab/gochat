# AGENTS.md

## Project state
- `gochat` is implemented under `backend/` (Go module `exemple.com`, Go 1.26.8): JWT auth, rooms, persisted messages, and per-room WebSocket broadcast/presence on PostgreSQL.
- Authoritative spec: `backend/instructions/instruction.md` (French). Entrypoint: `backend/cmd/api/main.go`; wiring: `internal/app`; generated sqlc code: `internal/db`.
- Migrations are embedded (`migrations/embed.go`) and auto-applied on API startup (idempotent); `cmd/migrate` backs `make migrate-up`.

## Commands (run from `backend/`)
- `make docker-up` starts PostgreSQL only (`docker compose up -d --wait postgres`); `make docker-down` stops the stack. `make run` runs the API locally and auto-migrates; defaults work without `.env`.
- `make build` builds `bin/api`; `make test` / `go test ./...` runs unit tests plus the WS integration test. Integration uses Testcontainers, so Docker is required (pulls `postgres:16-alpine`).
- `make test-integration` runs only `internal/ws -run Integration`; use `go test -race ./...` for the race check.
- `make sqlc` runs `sqlc generate` (Makefile adds `$(go env GOPATH)/bin` to PATH; sqlc v1.32.0 is installed there). Regenerate after editing `queries/` or the up migration; `sqlc.yaml` points the schema only at `migrations/000001_init.up.sql`.
- `docker compose up --build` runs the full app + postgres stack (distroless multi-stage image); `make docker-up && make run` is the expected local flow.

## Mandated stack and layout
- Stack: `net/http` + `slog`; `go-chi/chi/v5`; `coder/websocket`; `pgx/v5`; `golang-migrate/v4`; `golang-jwt/jwt/v5` + `bcrypt`; `caarlos0/env/v11`; `golang.org/x/time/rate`; tests with `testify` + `testcontainers-go`.
- Layout: `cmd/api`, `cmd/migrate`; `internal/{app,auth,config,db,domain,httpx,message,middleware,room,user,ws}`; `migrations/`, `queries/`, `sqlc.yaml`, `Makefile`, `.env.example`, `README.md`. `internal/app.New` is shared by `cmd/api` and the integration test.

## Invariants worth preserving
- API under `/api/v1`: `/auth/register`, `/auth/login` (rate-limited per IP), protected `/rooms`, `/rooms/{id}`, `/rooms/{id}/messages?before=&limit=`; WS at `/ws?room_id=<id>&token=<jwt>` (JWT also accepted via `Authorization: Bearer`).
- WS concurrency: `Hub` mutex-protects rooms; each `RoomHub` goroutine solely owns `clients` and all writes/closes of `client.send`; `readPump` persists before queueing `broadcast`; `writePump` is the only socket writer and pings; delivery is non-blocking; `closeOnce` avoids duplicate unregister; `Hub.Close` cancels context and waits via `WaitGroup`. Keep these invariants and comments intact.
- Errors: wrap with `fmt.Errorf("...: %w", err)`; map `domain` sentinel errors in `httpx`; no `panic` in application code (only recoverer middleware calls `recover`). Logs: `slog` JSON when `APP_ENV=production`/`prod`, text otherwise.
- Message JSON: `{"type":"message","room_id","user_id","username","content","created_at"}`; client input accepts plain text or `{"content":"..."}` (max 2000 chars); broadcast only after DB persistence.
- Tests: Hub tests use mock `Client`s with buffered `send` channels; integration test boots real `internal/app.New` with a testcontainers Postgres and two WS clients; keep both passing under `go test -race ./...`.
