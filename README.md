# huser — User Management API

Go + [Hertz](https://github.com/cloudwego/hertz) + [sqlc](https://sqlc.dev/) + PostgreSQL.

## Layout

```
.
├── main.go                   # entrypoint (config → pool → service → handler → router)
├── sqlc.yaml                 # sqlc config (pgx/v5)
├── Dockerfile                # multi-stage build → distroless image
├── docker-compose.yml        # db + migrate + app for local stack
├── db/
│   ├── migrations/           # golang-migrate SQL files
│   └── query/users.sql       # sqlc query definitions
└── internal/
    ├── auth/                 # JWT manager + bearer-token middleware
    ├── config/               # env loader
    ├── db/                   # sqlc-generated code
    ├── dto/                  # request/response shapes
    ├── handler/              # Hertz HTTP handlers
    ├── httpx/                # response helpers
    ├── server/               # router registration
    └── service/              # business logic (bcrypt, validation, error mapping)
```

## Quick start (Docker Compose)

```sh
cp .env.example .env          # set JWT_SECRET to something real
make compose-up               # builds app, starts postgres, runs migrations
curl localhost:8080/healthz
```

`make compose-up` brings up three services:

| Service   | Image / build              | Role                                        |
|-----------|----------------------------|---------------------------------------------|
| `db`      | `postgres:16-alpine`       | Database, persisted in the `db_data` volume |
| `migrate` | `migrate/migrate:v4.17.1`  | Runs `db/migrations` once and exits         |
| `app`     | local `Dockerfile`         | The Hertz API on `:8080`                    |

Tail logs with `make compose-logs`. Stop everything with `make compose-down` (data survives; add `-v` if you want a clean DB).

## Local development (without Docker)

1. Install tools:

   ```sh
   go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
   go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
   ```

2. Configure env:

   ```sh
   cp .env.example .env
   ```

3. Provision DB and run migrations:

   ```sh
   make migrate-up
   ```

4. Regenerate sqlc code (the repo already ships with generated files; rerun if you edit `db/query/*.sql`):

   ```sh
   make sqlc
   ```

5. Install deps and run:

   ```sh
   make tidy
   make run
   ```

## Endpoints

| Method | Path                             | Auth          | Description                |
|--------|----------------------------------|---------------|----------------------------|
| GET    | `/healthz`                       | —             | Liveness check             |
| POST   | `/api/v1/auth/login`             | —             | Email + password → tokens  |
| POST   | `/api/v1/auth/refresh`           | refresh token | New access + refresh pair  |
| GET    | `/api/v1/auth/me`                | bearer        | Current user profile       |
| POST   | `/api/v1/users`                  | —             | Register a new user        |
| GET    | `/api/v1/users?page=1&limit=20`  | bearer        | List users (paginated)     |
| GET    | `/api/v1/users/:id`              | bearer        | Get user by UUID           |
| PATCH  | `/api/v1/users/:id`              | bearer admin  | Partial update             |
| PUT    | `/api/v1/users/:id/password`     | bearer        | Reset password             |
| DELETE | `/api/v1/users/:id`              | bearer admin  | Delete user                |

### Login

```sh
curl -X POST localhost:8080/api/v1/auth/login \
  -H 'content-type: application/json' \
  -d '{"email":"alice@example.com","password":"s3cret-pass"}'
```

Response `200`:

```json
{
  "data": {
    "access_token": "eyJhbGciOi…",
    "access_expires_at": "2026-05-05T…",
    "refresh_token": "eyJhbGciOi…",
    "refresh_expires_at": "2026-05-12T…",
    "token_type": "Bearer",
    "user": { "id": "0d2…", "email": "alice@example.com", "role": "admin", "...": "..." }
  }
}
```

Send the access token on protected routes via `Authorization: Bearer <token>`. When it expires, exchange the refresh token at `POST /api/v1/auth/refresh`.

### Create user

```sh
curl -X POST localhost:8080/api/v1/users \
  -H 'content-type: application/json' \
  -d '{
    "email": "alice@example.com",
    "username": "alice",
    "full_name": "Alice Doe",
    "password": "s3cret-pass",
    "role": "admin"
  }'
```

Response `201`:

```json
{
  "data": {
    "id": "0d2…",
    "email": "alice@example.com",
    "username": "alice",
    "full_name": "Alice Doe",
    "role": "admin",
    "is_active": true,
    "created_at": "2026-05-05T…",
    "updated_at": "2026-05-05T…"
  }
}
```

### Errors

```json
{ "error": "email_taken", "message": "email already taken" }
```

| Code                  | HTTP |
|-----------------------|------|
| `invalid_request`     | 400  |
| `invalid_id`          | 400  |
| `unauthorized`        | 401  |
| `invalid_credentials` | 401  |
| `invalid_token`       | 401  |
| `token_expired`       | 401  |
| `forbidden`           | 403  |
| `user_inactive`       | 403  |
| `not_found`           | 404  |
| `email_taken`         | 409  |
| `username_taken`      | 409  |
| `internal_error`      | 500  |

## Notes

- Passwords are hashed with bcrypt (`BCRYPT_COST`, default `10`). Hashes are never returned in responses.
- `PATCH /users/:id` accepts any subset of `email`, `username`, `full_name`, `role`, `is_active` — omitted fields keep their current value (sqlc `COALESCE` pattern).
- Pagination is offset-based; `limit` is capped at `100`.
- The `users_email_key` / `users_username_key` unique-constraint violations are mapped to `409`. Add new constraints in `mapUniqueViolation` (`internal/service/user.go`) when you extend the schema.
- JWTs are signed with HS256. Set `JWT_SECRET` to a long random value in production (e.g. `openssl rand -hex 32`). Access tokens default to 15 minutes, refresh tokens to 7 days — tune via `JWT_ACCESS_TTL` / `JWT_REFRESH_TTL` (Go duration strings, e.g. `30m`, `24h`).
- Tokens are stateless; revocation is best-effort via short access TTLs. Add a denylist or rotating jti store if you need explicit logout.
