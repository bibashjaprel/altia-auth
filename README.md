# Altia Auth
Ready-to-use authentication microservice built with Gin and PostgreSQL.

## Features
- 1. User Registration & Login ✅
- 2. Token Management (issue/refresh/revoke) ✅
- 3. Forgot / Reset Password
- 4. Email Verification
- 5. User Profile & Management (get current user ✅, update/list/delete pending)
- 6. Roles & Permissions (Admin)
- 7. Misc / Optional

See [API_ENDPOINTS.md](API_ENDPOINTS.md) for the full endpoint list and status.

## Project layout
```
cmd/server/        entrypoint (main.go)
config/             env loading + Config struct
internal/database/  Postgres connection pool
internal/models/     DB row structs
internal/repository/ database/sql data access (users, tokens)
internal/service/    business logic (AuthService)
internal/dto/         request/response shapes
internal/handler/     Gin HTTP handlers
internal/middleware/  JWT auth middleware
internal/routes/      route registration
docs/schema.sql      Postgres schema
```

## Getting started
```bash
cp .env.example .env   # fill in DB + JWT secrets
psql -f docs/schema.sql <your-db>
go run ./cmd/server
```

## Auth flow
- `POST /auth/register` — create a user (bcrypt-hashed password)
- `POST /auth/login` — verify credentials, update `last_login_at`, issue an access token (JWT, short-lived) and a refresh token (opaque, stored, revocable)
- `POST /auth/refresh` — rotates the refresh token (old one is revoked) and issues a new pair
- `POST /auth/logout` — revokes the given refresh token
- `GET /auth/user` — returns the current user; requires `Authorization: Bearer <access_token>`

## Running tests
```bash
go test ./...
```
