# TaskFlow — Soniraja

A minimal but production-quality task management API built in Go.

## Tech stack

- **Language:** Go 1.23
- **Router:** chi v5
- **Database:** PostgreSQL 16
- **ORM/SQL:** sqlx (raw SQL, no magic)
- **Auth:** JWT (HS256, 24h expiry) + bcrypt (cost 12)
- **Migrations:** golang-migrate (via Docker image)
- **Container:** distroless/static runtime image (~8MB)

---

## Architecture decisions

**Handler → Service → Repository** — three strict layers. Handlers parse HTTP and write responses. Services own business logic and authorization. Repositories speak SQL only. No layer knows about the layer above it.

**Interface-based repositories** — every repo is defined as an interface. Services depend on the interface, not the concrete type. Swap to an in-memory implementation for tests without touching business logic.

**Sentinel errors in service layer** — `ErrNotFound`, `ErrForbidden`, `ErrUnauthorized` are returned from services and mapped to HTTP status codes in handlers via `errors.Is()`. The service layer has zero knowledge of HTTP.

**PostgreSQL native enums** — `task_status` and `task_priority` are real Postgres `ENUM` types, not varchars. The DB enforces valid values at the constraint level.

**Nullable fields as pointer types** — `description`, `assignee_id`, `due_date` are `*string` / `*uuid.UUID` / `*time.Time`. This avoids `sql.NullString` noise everywhere and maps cleanly to JSON `null`.

**What was intentionally left out:** pagination (would add `?page=&limit=` with `OFFSET`/`LIMIT`), refresh tokens (out of scope for 24h JWT), and a full test suite (would use `testcontainers-go` with a real Postgres per test run).

---

## Running locally

Requires: Docker + Docker Compose. Nothing else.

```bash
git clone https://github.com/Soniraja17/taskflow-soniraja
cd taskflow-soniraja
cp .env.example .env
docker compose up --build
```

API is available at `http://localhost:8080`.

Migrations and seed data run automatically on first start.

---

## Running migrations manually

Migrations run automatically via the `migrate` service in `docker-compose.yml`. To run manually:

```bash
docker run --rm \
  -v $(pwd)/backend/migrations:/migrations \
  --network taskflow-soniraja_default \
  migrate/migrate \
  -path=/migrations \
  -database="postgres://taskflow:taskflow_pass@db:5432/taskflow_db?sslmode=disable" \
  up
```

---

## Test credentials

Seed user created automatically on first boot:

```
Email:    test@example.com
Password: password123
```

---

## API reference

### Auth

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/auth/register` | No | Register new user |
| POST | `/auth/login` | No | Login, returns JWT |

**Register**
```json
POST /auth/register
{ "name": "Jane Doe", "email": "jane@example.com", "password": "password123" }

201 { "token": "...", "user": { "id": "...", "name": "Jane Doe", "email": "jane@example.com" } }
400 { "error": "validation failed", "fields": { "email": "is required" } }
```

**Login**
```json
POST /auth/login
{ "email": "jane@example.com", "password": "password123" }

200 { "token": "...", "user": { ... } }
401 { "error": "invalid credentials" }
```

### Projects

All require `Authorization: Bearer <token>`.

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/projects` | List projects owned by or assigned in |
| POST | `/projects` | Create project |
| GET | `/projects/:id` | Get project + tasks |
| PATCH | `/projects/:id` | Update name/description (owner only) |
| DELETE | `/projects/:id` | Delete project + tasks (owner only) |

### Tasks

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/projects/:id/tasks` | List tasks (`?status=todo&assignee=uuid`) |
| POST | `/projects/:id/tasks` | Create task |
| PATCH | `/tasks/:id` | Update task fields |
| DELETE | `/tasks/:id` | Delete task (project owner only) |

### Error responses

```json
400 { "error": "validation failed", "fields": { "title": "is required" } }
401 { "error": "unauthorized" }
403 { "error": "forbidden" }
404 { "error": "not found" }
500 { "error": "internal error" }
```

---

## What I'd do with more time

- **Pagination** on list endpoints (`?page=1&limit=20` with `LIMIT`/`OFFSET`)
- **`GET /projects/:id/stats`** — task counts grouped by status and assignee in a single `GROUP BY` query
- **Integration tests** using `testcontainers-go` — spin up real Postgres per test run, no mocks
- **Refresh tokens** — short-lived access tokens + longer-lived refresh tokens stored in DB
- **Rate limiting** on auth endpoints to prevent brute force
- **Request body size limit** middleware to prevent large payload attacks
