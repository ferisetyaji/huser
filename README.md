# huser — User & Employee Management API

Go + [Hertz](https://github.com/cloudwego/hertz) + [sqlc](https://sqlc.dev/) + PostgreSQL.

Modules:
- **users** — registration, login, JWT auth, profile, role-based access
- **employees** — HR profile (department, position, salary, hire date) linked 1:1 to a user
- **attendances** — daily check-in / check-out per employee, plus admin manual entry
- **permissions** — fine-grained permission codes (e.g. `user.read`, `product.write`) granted directly to users; embedded in access-token claims for in-process auth checks

## Layout

```
.
├── main.go                          # entrypoint (config → pool → service → handler → router)
├── sqlc.yaml                        # sqlc config (pgx/v5)
├── Dockerfile                       # multi-stage build → distroless image
├── docker-compose.yml               # db + migrate + app for local stack
├── db/
│   ├── migrations/                  # golang-migrate SQL files
│   │   ├── 000001_create_users.*
│   │   ├── 000002_create_employees.*
│   │   ├── 000003_create_attendances.*
│   │   ├── 000004_create_permissions.*    # + seeds default permission catalog
│   │   └── 000005_create_user_permissions.* # + auto-grants all perms to existing role=admin users
│   └── query/
│       ├── users.sql                # sqlc query definitions
│       ├── employees.sql
│       ├── attendances.sql
│       ├── permissions.sql
│       └── user_permissions.sql
└── internal/
    ├── auth/                        # JWT manager + bearer-token middleware
    ├── config/                      # env loader
    ├── db/                          # sqlc-generated code (one *.sql.go per table)
    ├── dto/                         # request / response shapes (auth, user, employee, attendance)
    ├── handler/                     # Hertz HTTP handlers
    ├── httpx/                       # response helpers
    ├── server/                      # router registration
    └── service/                     # business logic (bcrypt, validation, error mapping)
```

Schema relationships:

```
users (1) ──< (1) employees (1) ──< (N) attendances
        ON DELETE CASCADE       ON DELETE CASCADE

users (N) ──< user_permissions >── (N) permissions
                  ON DELETE CASCADE on both sides
```

## Permissions model

`permissions` is a flat catalog of codes (e.g. `user.read`, `product.write`, `permission.assign`). Each user can be granted any number of permissions via the `user_permissions` join table.

- On **login** / **refresh**, the user's permission codes are loaded and embedded into the access-token JWT under the `perms` claim. Refresh tokens stay slim (no perms) — perms are re-fetched on every refresh, so revoking a permission takes effect at most one access-TTL later.
- `auth.RequirePermission("code", ...)` (in `internal/auth/middleware.go`) checks the JWT for **all** listed codes; `auth.RequireAnyPermission(...)` allows the request if **any** match. The legacy `auth.RequireRole(...)` is still around for coarse role gating.
- Migration `000005` auto-grants the entire seeded catalog to any existing user whose `users.role = 'admin'`. New admins (created after the migration runs) must be granted permissions explicitly via the API.

### Default seeded permissions

`user.read`, `user.write`, `user.delete`, `employee.read`, `employee.write`, `employee.delete`, `attendance.read`, `attendance.write`, `attendance.delete`, `permission.read`, `permission.write`, `permission.delete`, `permission.assign`.

Add new codes either by inserting rows or via `POST /api/v1/permissions`.

### Endpoints

Base path: `/api/v1`. JSON in / JSON out. All endpoints below require a valid access token.

| Method | Path                                          | Required permission   | Notes                                                           |
|--------|-----------------------------------------------|------------------------|-----------------------------------------------------------------|
| GET    | `/permissions`                                | `permission.read`      | paginated catalog of all known permission codes                 |
| GET    | `/permissions/:id`                            | `permission.read`      |                                                                 |
| POST   | `/permissions`                                | `permission.write`     | body `{ code, description }`                                    |
| PATCH  | `/permissions/:id`                            | `permission.write`     | partial update of `code` / `description`                        |
| DELETE | `/permissions/:id`                            | `permission.delete`    | cascades through `user_permissions`                             |
| GET    | `/users/:id/permissions`                      | any authenticated      | list permissions currently granted to the user                  |
| POST   | `/users/:id/permissions`                      | `permission.assign`    | body `{ permission_id? }` **or** `{ code? }` — grants one perm  |
| PUT    | `/users/:id/permissions`                      | `permission.assign`    | body `{ codes: [...] }` — replaces the user's entire set        |
| DELETE | `/users/:id/permissions/:permissionId`        | `permission.assign`    |                                                                 |

`POST /auth/login` and `POST /auth/refresh` responses now include a top-level `permissions: [...]` array so the client doesn't have to decode the JWT to learn the user's grants.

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

## Configuration

Environment variables (loaded from `.env` if present):

| Var                | Default                                                            | Notes                                       |
|--------------------|--------------------------------------------------------------------|---------------------------------------------|
| `HTTP_ADDR`        | `:8080`                                                            | Hertz listen address                        |
| `DATABASE_URL`     | —                                                                  | Required. pgx-compatible DSN                |
| `BCRYPT_COST`      | `10`                                                               | Higher = slower hashing                     |
| `JWT_SECRET`       | —                                                                  | Required. Long random string                |
| `JWT_ACCESS_TTL`   | `15m`                                                              | Go duration                                 |
| `JWT_REFRESH_TTL`  | `168h`                                                             | Go duration                                 |
| `JWT_ISSUER`       | `huser`                                                            | `iss` claim                                 |

## Endpoints

All `/api/v1/*` paths return `{ "data": ... }` on success and `{ "error": "...", "message": "..." }` on failure. `bearer` = valid access token; `admin` = bearer **and** role `admin`.

### Auth & Users

| Method | Path                              | Auth          | Description                |
|--------|-----------------------------------|---------------|----------------------------|
| GET    | `/healthz`                        | —             | Liveness check             |
| POST   | `/api/v1/auth/login`              | —             | Email + password → tokens  |
| POST   | `/api/v1/auth/refresh`            | refresh token | New access + refresh pair  |
| GET    | `/api/v1/auth/me`                 | bearer        | Current user profile       |
| POST   | `/api/v1/users`                   | —             | Register a new user        |
| GET    | `/api/v1/users?page=1&limit=20`   | bearer        | List users (paginated)     |
| GET    | `/api/v1/users/:id`               | bearer        | Get user by UUID           |
| PATCH  | `/api/v1/users/:id`               | admin         | Partial update             |
| PUT    | `/api/v1/users/:id/password`      | bearer        | Reset password             |
| DELETE | `/api/v1/users/:id`               | admin         | Delete user                |

### Employees

| Method | Path                                          | Auth   | Description                                     |
|--------|-----------------------------------------------|--------|-------------------------------------------------|
| GET    | `/api/v1/employees?page=1&limit=20`           | bearer | List employees (paginated)                      |
| GET    | `/api/v1/employees/:id`                       | bearer | Get employee by UUID                            |
| GET    | `/api/v1/employees/by-user/:userId`           | bearer | Get employee profile linked to a user           |
| POST   | `/api/v1/employees`                           | admin  | Create employee profile for an existing user    |
| PATCH  | `/api/v1/employees/:id`                       | admin  | Partial update                                  |
| DELETE | `/api/v1/employees/:id`                       | admin  | Delete employee profile                         |

### Attendances

| Method | Path                                              | Auth   | Description                                       |
|--------|---------------------------------------------------|--------|---------------------------------------------------|
| POST   | `/api/v1/attendances/check-in`                    | bearer | Current user check-in (uses their employee link)  |
| POST   | `/api/v1/attendances/check-out`                   | bearer | Current user check-out                            |
| GET    | `/api/v1/attendances/me?page=1&limit=20`          | bearer | Current user's attendance history                 |
| GET    | `/api/v1/attendances/:id`                         | bearer | Get attendance by UUID                            |
| GET    | `/api/v1/attendances?page=1&limit=20`             | admin  | List all attendances                              |
| GET    | `/api/v1/attendances/by-employee/:employeeId`     | admin  | List attendance for a specific employee           |
| POST   | `/api/v1/attendances`                             | admin  | Manual entry (any employee, any date)             |
| PATCH  | `/api/v1/attendances/:id`                         | admin  | Partial update                                    |
| DELETE | `/api/v1/attendances/:id`                         | admin  | Delete attendance record                          |

## Examples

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
    "access_expires_at": "2026-05-09T…",
    "refresh_token": "eyJhbGciOi…",
    "refresh_expires_at": "2026-05-16T…",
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
    "created_at": "2026-05-09T…",
    "updated_at": "2026-05-09T…"
  }
}
```

### Create employee

Each user can have at most one employee profile (`employees.user_id` is `UNIQUE`). Create the user first, then attach an employee profile:

```sh
curl -X POST localhost:8080/api/v1/employees \
  -H 'content-type: application/json' \
  -H "authorization: Bearer $ADMIN_TOKEN" \
  -d '{
    "user_id": "0d2…",
    "employee_code": "EMP-001",
    "department": "Engineering",
    "position": "Backend Engineer",
    "phone": "+62-812-0000-0000",
    "address": "Jakarta",
    "hire_date": "2026-01-15",
    "salary": 15000000
  }'
```

Response `201`:

```json
{
  "data": {
    "id": "8a1…",
    "user_id": "0d2…",
    "employee_code": "EMP-001",
    "department": "Engineering",
    "position": "Backend Engineer",
    "phone": "+62-812-0000-0000",
    "address": "Jakarta",
    "hire_date": "2026-01-15",
    "salary": 15000000,
    "is_active": true,
    "created_at": "2026-05-09T…",
    "updated_at": "2026-05-09T…"
  }
}
```

`salary` is stored as `BIGINT` — pick a single unit (e.g. rupiah, or cents) and stick to it across the codebase.

Update an employee partially (only the fields you send are applied):

```sh
curl -X PATCH localhost:8080/api/v1/employees/8a1… \
  -H 'content-type: application/json' \
  -H "authorization: Bearer $ADMIN_TOKEN" \
  -d '{ "position": "Tech Lead", "salary": 22000000 }'
```

### Attendance — check in / check out

The current user's identity is taken from the JWT, then resolved to an employee via `employees.user_id`. The user must already have an employee profile.

```sh
curl -X POST localhost:8080/api/v1/attendances/check-in \
  -H "authorization: Bearer $TOKEN"
```

Response `200`:

```json
{
  "data": {
    "id": "f44…",
    "employee_id": "8a1…",
    "date": "2026-05-09",
    "check_in": "2026-05-09T08:01:23Z",
    "check_out": null,
    "status": "present",
    "notes": "",
    "created_at": "2026-05-09T08:01:23Z",
    "updated_at": "2026-05-09T08:01:23Z"
  }
}
```

A second check-in on the same day returns `409 already_checked_in`. Check-out:

```sh
curl -X POST localhost:8080/api/v1/attendances/check-out \
  -H "authorization: Bearer $TOKEN"
```

Returns `409 not_checked_in` if there is no record for today, or `409 already_checked_out` if `check_out` is already filled.

### Attendance — admin manual entry

Use this to back-fill leave / absence / sick days, or fix a missed punch:

```sh
curl -X POST localhost:8080/api/v1/attendances \
  -H 'content-type: application/json' \
  -H "authorization: Bearer $ADMIN_TOKEN" \
  -d '{
    "employee_id": "8a1…",
    "date": "2026-05-08",
    "status": "leave",
    "notes": "annual leave"
  }'
```

Allowed `status` values: `present`, `absent`, `late`, `leave`, `sick`. `check_in` / `check_out` are optional RFC3339 timestamps. The unique `(employee_id, date)` constraint means each employee has at most one record per day.

## Errors

```json
{ "error": "email_taken", "message": "email already taken" }
```

| Code                     | HTTP | Meaning                                                |
|--------------------------|------|--------------------------------------------------------|
| `invalid_request`        | 400  | Body or query failed validation                        |
| `invalid_id`             | 400  | Path param is not a UUID                               |
| `invalid_hire_date`      | 400  | `hire_date` not in `YYYY-MM-DD`                        |
| `invalid_date`           | 400  | Attendance `date` not in `YYYY-MM-DD`                  |
| `invalid_status`         | 400  | Attendance `status` not in the allowed set             |
| `unauthorized`           | 401  | Missing or invalid bearer token                        |
| `invalid_credentials`    | 401  | Login email / password mismatch                        |
| `invalid_token`          | 401  | Malformed or wrong-type JWT                            |
| `token_expired`          | 401  | Access or refresh token expired                        |
| `forbidden`              | 403  | Authenticated, but role lacks permission               |
| `user_inactive`          | 403  | `users.is_active = false`                              |
| `not_found`              | 404  | Resource (user / employee / attendance) does not exist |
| `user_not_found`         | 404  | Referenced `user_id` does not exist (employee create)  |
| `employee_not_found`     | 404  | Referenced employee does not exist                     |
| `email_taken`            | 409  | `users.email` unique violation                         |
| `username_taken`         | 409  | `users.username` unique violation                      |
| `employee_code_taken`    | 409  | `employees.employee_code` unique violation             |
| `user_already_employee`  | 409  | User already has an employee profile                   |
| `attendance_exists`      | 409  | Attendance for that `(employee, date)` already exists  |
| `already_checked_in`     | 409  | Today's check-in already recorded                      |
| `already_checked_out`    | 409  | Today's check-out already recorded                     |
| `not_checked_in`         | 409  | Cannot check out without a check-in                    |
| `internal_error`         | 500  | Unexpected error                                       |

## Notes

### Auth
- Passwords are hashed with bcrypt (`BCRYPT_COST`, default `10`). Hashes are never returned in responses.
- JWTs are signed with HS256. Set `JWT_SECRET` to a long random value in production (e.g. `openssl rand -hex 32`).
- Access tokens default to 15 minutes, refresh tokens to 7 days — tune via `JWT_ACCESS_TTL` / `JWT_REFRESH_TTL`.
- Tokens are stateless; revocation is best-effort via short access TTLs. Add a denylist or rotating jti store if you need explicit logout.

### Users
- `PATCH /users/:id` accepts any subset of `email`, `username`, `full_name`, `role`, `is_active` — omitted fields keep their current value (sqlc `COALESCE` pattern).
- `users_email_key` / `users_username_key` unique-constraint violations are mapped to `409`. Add new constraints in `mapUniqueViolation` (`internal/service/user.go`) when you extend the schema.

### Employees
- `employees.user_id` is `UNIQUE` and `ON DELETE CASCADE` — deleting a user removes their employee profile (and their attendance records via the next FK).
- `hire_date` is a `DATE`; clients send and receive it as `YYYY-MM-DD`.
- `salary` is `BIGINT` with no decimals — pick a unit and stay consistent.
- All employee routes require auth; mutations (`POST` / `PATCH` / `DELETE`) require role `admin`.

### Attendances
- `attendances.employee_id` is `ON DELETE CASCADE` and `(employee_id, date)` is `UNIQUE`.
- `check-in` / `check-out` resolve the current user → employee via `users.id = employees.user_id`. A user without an employee profile gets `404 employee_not_found`.
- `check-in` is partially idempotent: if an admin pre-created today's record (e.g. status `leave`) but `check_in` is still null, calling `/check-in` fills it in instead of failing.
- `status` is validated against `present | absent | late | leave | sick`. Add new values in `allowedAttendanceStatuses` (`internal/service/attendance.go`).
- `PATCH /attendances/:id` uses the `COALESCE` pattern, so you cannot clear `check_in` / `check_out` back to NULL via update — delete and recreate if you need that.

### Pagination
- All list endpoints accept `?page=1&limit=20`. `page` defaults to `1`, `limit` defaults to `20`, capped at `100`.
- Responses share the same envelope: `{ items, total, page, limit }`.

### Adding a new module
1. Add a migration in `db/migrations/` (next sequence number).
2. Add queries in `db/query/<table>.sql` and run `make sqlc` (or hand-write the `*.sql.go` mirroring `internal/db/users.sql.go`).
3. Add `internal/dto/<thing>.go`, `internal/service/<thing>.go`, `internal/handler/<thing>.go`.
4. Wire the new service + handler in `main.go`, then register routes in `internal/server/server.go`.
