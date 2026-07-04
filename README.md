# Portfolio API (`portfolio-api`)

The Go REST backend for the Portfolio_System. It owns all data, business rules,
authentication, file storage, and email notification, and exposes JSON endpoints
under `/api/v1`. It is the single source of truth consumed by the `portfolio-web`
frontend over a cross-origin HTTP API.

## Tech Stack

- **Go 1.25+** with the standard `net/http` server
- **chi** (`github.com/go-chi/chi/v5`) for routing and middleware
- **PostgreSQL** accessed via **pgx** (`github.com/jackc/pgx/v5`)
- **golang-migrate** for schema migrations
- **golang-jwt/jwt v5** for HS256 token signing/verification
- **golang.org/x/crypto/bcrypt** for password hashing
- **pgregory.net/rapid** for property-based tests

## Architecture

A layered structure keeps HTTP concerns, business logic, and persistence
separate:

```
portfolio-api/
├── cmd/
│   ├── server/main.go        # entrypoint: config load, DB pool, router, server
│   ├── migrate/main.go       # golang-migrate runner (no CLI required)
│   └── createdb/main.go      # create the target database if it is missing
├── internal/
│   ├── config/               # environment variable loading & validation (+ .env)
│   ├── http/
│   │   ├── router/           # /api/v1 route table + middleware wiring
│   │   ├── middleware/       # correlation, CORS, recovery, rate-limit, auth
│   │   ├── handlers/         # request decoding + response rendering
│   │   ├── docs/             # embedded OpenAPI spec + Swagger UI
│   │   └── render/           # JSON success + error envelope
│   ├── auth/                 # bcrypt hashing, JWT issue/verify/refresh
│   ├── domain/               # entities + validation rules
│   ├── service/              # business logic (slug, content, media, contact)
│   ├── repository/           # PostgreSQL access (pgx)
│   └── notify/               # Contact_Notifier (SMTP)
├── migrations/               # golang-migrate SQL files
└── .env.example
```

### Request pipeline

Every request flows through a fixed middleware chain before reaching a handler:

```
correlation-id → CORS → recovery → rate-limit (contact only) → auth (admin only) → handler
```

- **Correlation-ID** — honors an incoming `X-Correlation-ID` or generates one,
  and binds it to the logger and every error envelope.
- **CORS** — emits `Access-Control-*` headers only for origins in the configured
  allow-list.
- **Recovery** — converts panics into a sanitized `INTERNAL` 500 JSON response.
- **Rate-limit** — scoped to `POST /contact`: max 5 submissions per source IP per
  60-second window.
- **Auth** — scoped to `/admin/*`: verifies the JWT signature and expiry.

## Getting Started

### Prerequisites

- Go 1.25 or newer
- PostgreSQL 15 or newer

No standalone CLI tools are required. Database creation and migrations run
through the bundled Go commands under `cmd/`.

### 1. Configure the environment

Copy the example file and fill in real values:

```bash
cp .env.example .env
```

The bundled commands (`server`, `migrate`, `createdb`) automatically load a
local `.env` file at startup. Real environment variables always take precedence
over `.env` values, so the same binaries work unchanged in production where
configuration comes from the process environment.

### 2. Create the database (optional)

If the database named in `DATABASE_URL` does not exist yet, create it without
needing the `psql` CLI:

```bash
go run ./cmd/createdb
```

### 3. Run database migrations

Apply all migrations (no `migrate` CLI required):

```bash
go run ./cmd/migrate up
```

Other supported commands:

```bash
go run ./cmd/migrate down 1    # roll back the last migration
go run ./cmd/migrate version   # print the current schema version
go run ./cmd/migrate force 1   # force a version (clear a dirty state)
```

### 4. Run the server

```bash
go run ./cmd/server
```

The server listens on the address derived from `PORT` (default `:8080`) and
serves the API under `/api/v1`. A health check is available at
`GET /api/v1/health`, and interactive API docs (Swagger UI) at
`GET /api/v1/docs`.

### Build a binary

```bash
go build -o bin/server ./cmd/server
./bin/server
```

## Configuration

All values are read from environment variables. Required values cause a fast
startup failure when missing.

| Variable | Required | Default | Purpose |
|----------|:--------:|---------|---------|
| `PORT` | no | `8080` | HTTP listen port (bare port or `:port`) |
| `DATABASE_URL` | yes | — | PostgreSQL connection string |
| `JWT_SECRET` | yes | — | HS256 signing secret |
| `JWT_TTL` | no | `24h` | Token lifetime (capped at 24h) |
| `CORS_ALLOWED_ORIGINS` | no | — | Comma-separated origin allow-list |
| `ADMIN_NOTIFY_EMAIL` | yes | — | Destination for contact notifications |
| `SMTP_HOST` | yes | — | SMTP server host |
| `SMTP_PORT` | no | `587` | SMTP server port |
| `SMTP_USERNAME` | no | — | SMTP auth username |
| `SMTP_PASSWORD` | no | — | SMTP auth password |
| `SMTP_FROM` | yes | — | From address for notifications |
| `MEDIA_STORAGE_PATH` | yes | — | Filesystem path for uploaded media |
| `MEDIA_BASE_URL` | yes | — | Public base URL for media references |
| `BLOG_ENABLED` | no | `false` | Feature flag for the optional blog endpoints |

## API Reference

Base path: `/api/v1`. All responses are JSON. `🔒` marks endpoints that require a
valid JWT bearer token (`Authorization: Bearer <token>`).

Interactive documentation is available at `GET /api/v1/docs` (Swagger UI), backed
by the OpenAPI spec served at `GET /api/v1/docs/openapi.yaml`. The spec source
lives at `internal/http/docs/openapi.yaml` and is embedded into the binary.

Note: There is a `POST /users` endpoint that creates a user given `email` and
`password`. The password is stored as a bcrypt hash. In the current codebase
this route is registered as public (no Authorization header required). If you
intend to restrict user creation to admins, move the route under the protected
admin group in `internal/http/router/router.go` and update the OpenAPI spec.

### Health

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Liveness/readiness check (`ok` / `degraded`) |
| GET | `/docs` | Swagger UI |
| GET | `/docs/openapi.yaml` | Raw OpenAPI 3.0 specification |

### Authentication

| Method | Path | Auth | Description |
|--------|------|:----:|-------------|
| POST | `/auth/login` | — | Email + password → JWT |
| POST | `/auth/refresh` | 🔒 | Valid token → renewed JWT |

### Public content (read)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/profile` | Profile fields + social links + CV reference |
| GET | `/projects` | All projects; `?technology=<id>` filter |
| GET | `/projects/{slug}` | Project detail, or 404 |
| GET | `/technologies` | All technologies |
| GET | `/skills` | Skills grouped by category |
| GET | `/experience` | Experiences, start date descending |
| GET | `/education` | Education entries, start date descending |
| GET | `/certifications` | Certifications, issue date descending |
| GET | `/blog` | Published posts; `?category=` / `?tag=` filters *(blog enabled)* |
| GET | `/blog/{slug}` | Published post detail; 404 if draft *(blog enabled)* |
| GET | `/media/{ref}` | Retrieve a stored media asset |
| POST | `/contact` | Submit a contact message (rate limited) |

### Admin (protected) 🔒

| Method | Path | Description |
|--------|------|-------------|
| PUT | `/admin/profile` | Update profile |
| POST/PUT/DELETE | `/admin/social-links[/{id}]` | Manage social links |
| POST/PUT/DELETE | `/admin/projects[/{id}]` | Manage projects (+ tech & images) |
| POST/DELETE | `/admin/technologies[/{id}]` | Manage technologies |
| POST/PUT/DELETE | `/admin/skill-categories[/{id}]` | Manage skill categories |
| POST/PUT/DELETE | `/admin/skills[/{id}]` | Manage skills |
| POST/PUT/DELETE | `/admin/experience[/{id}]` | Manage experience |
| POST/PUT/DELETE | `/admin/education[/{id}]` | Manage education |
| POST/PUT/DELETE | `/admin/certifications[/{id}]` | Manage certifications |
| GET | `/admin/messages` | List messages, created descending |
| PATCH | `/admin/messages/{id}/read` | Mark a message read |
| DELETE | `/admin/messages/{id}` | Delete a message |
| POST | `/admin/media` | Upload a file (image: JPEG/PNG/WebP, CV: PDF; ≤10 MB) |
| GET | `/admin/dashboard` | Summary counts + recent messages |
| POST/PUT/DELETE | `/admin/blog/*` | Manage posts/categories/tags *(blog enabled)* |

### Error envelope

Errors use a uniform JSON envelope carrying a stable code, a human-readable
message, and the request correlation ID:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "full_name is required",
    "correlationId": "b1f2c3d4-..."
  }
}
```

| Code | HTTP status |
|------|:-----------:|
| `VALIDATION_ERROR` | 400 |
| `UNAUTHORIZED` | 401 |
| `NOT_FOUND` | 404 |
| `CONFLICT` | 409 |
| `PAYLOAD_TOO_LARGE` | 413 |
| `UNSUPPORTED_MEDIA_TYPE` | 415 |
| `RATE_LIMITED` | 429 |
| `INTERNAL` | 500 |

Internal (500) errors never expose stack traces or implementation detail.

## Testing

```bash
go build ./...      # compile
go vet ./...        # static analysis
go test ./...       # run unit and property-based tests
```

Property-based tests use `pgregory.net/rapid` and run a minimum of 100 iterations
each. Tests that exercise persistence expect an ephemeral PostgreSQL instance;
the SMTP notifier is replaced with a spy and media storage uses a temp directory.

## License

Part of the Portfolio_System project.
