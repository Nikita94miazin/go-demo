## Catalog API (Gin + Ent + Atlas + Postgres)

## Goals
- **CRUD for multiple entities**
- **Relational schema**: one-to-many
- **Atlas migrations** ("Alembic for Go")
- **Dockerized DB and API**
- **OpenAPI/Swagger docs**
- **JWT auth**: access + refresh

## Domain
- **User**: authentication
- **Category**: parent
- **Product**: child (many-to-one `Category`)

### Relationships
- **One-to-many**: `Category (1)` → `Product (N)`

## Endpoints (v1)

### Auth
- `POST /api/v1/auth/register` — create user (email, password)
- `POST /api/v1/auth/login` — issue `access_token` (15m) + `refresh_token` (7d)
- `POST /api/v1/auth/refresh` — rotate access token
- `POST /api/v1/auth/me` — get current user (requires `Authorization: Bearer <token>`)

### Categories (protected)
- `POST /api/v1/categories` — create
- `GET /api/v1/categories` — list (filter `?q=`, pagination `?limit=&offset=`)
- `GET /api/v1/categories/:id` — get by id
- `PUT /api/v1/categories/:id` — full update
- `PATCH /api/v1/categories/:id` — partial update
- `DELETE /api/v1/categories/:id` — delete (soft delete optional)

### Products (protected)
- `POST /api/v1/products` — create (requires `category_id`)
- `GET /api/v1/products` — list (filter by `category_id`, search `q`, pagination)
- `GET /api/v1/products/:id` — get by id
- `PUT /api/v1/products/:id` — update
- `PATCH /api/v1/products/:id` — partial update
- `DELETE /api/v1/products/:id` — delete

High-level choices (stable ecosystem picks)
- Web: Gin (routing, middleware)
- ORM: Ent (type-safe models, query builders)
- Migrations: Atlas (generate from Ent → apply)
- Auth: JWT (access+refresh), bcrypt for passwords
- Docs: swaggo/swag (OpenAPI v3), gin-swagger
- Config: env (envconfig or viper; keep it simple with env vars)
- Logging: zerolog or slog (JSON logs)
- Validation: go-playground/validator
- Testing: testify + httptest (handlers), dockertest (optional)
- DB: Postgres (primary), (optional) pgx driver through Ent

Plan

cmd/api/main.go
  - Wire everything: config → db → repositories → handlers → router → serve

internal/config/
  - Load env, validate required vars, centralized Config struct
  - Typical vars: PORT, DB_DSN, JWT_ACCESS_TTL, JWT_REFRESH_TTL, JWT_SECRET

internal/db/
  - Ent client init & shutdown hooks
  - Atlas helpers to run migrations at startup (dev) or via Makefile (prod)
  - Optional seed utilities for local dev

internal/auth/
  - Password hashing/verify
  - JWT issue/verify/rotate
  - Auth middleware (parse Bearer, attach user to context)

internal/http/middleware/
  - AuthRequired, Recovery, RequestID, Logger, CORS
  - Pagination/Query parsing helpers (limit/offset, q, category_id)

internal/http/handlers/
  - AuthHandler: register/login/refresh/me
  - CategoryHandler: CRUD + list w/ search & pagination
  - ProductHandler: CRUD + list w/ category filter, search, pagination
  - Each handler returns consistent error JSON (problem+json like)

internal/http/router.go
  - Mount v1 routes, attach middleware, swagger endpoint

internal/repository/ (optional)
  - Thin abstraction over Ent if you want clear testing seams

ent/schema/
  - User, Category, Product (with edges, constraints, indexes)

migrations/
  - Atlas migration files generated from Ent diff

docs/
  - Generated swagger

Dockerfile, docker-compose.yml
  - API + Postgres (and a separate “migrate” service if you like)

Makefile
  - tidy, generate, migrate, run, test, lint, swagger, seed

.env.example
  - Safe defaults for local dev

Database migration
1. Run db with docker-compose up -d 
2. Install atlas with 
`brew install ariga/tap/atlas`
Verify that atlas is installed
`atlas version`
The result should be similar to 
`atlas version v0.36.3-46df069-canary`
3. Skip this step if you don't change anything in db schema, else run
`make generate-ent`
3. Use make to manage migration
 - make `migrate-diff name=<migration_name>` - creates new migration in ./migrations folder similar to python `alembic revision --autogenerate -m "<commit message>"`
 - `make migrate-apply` - implement changes for current db. Similar to python `alembic upgrade head`
 - `make migrate-status` - check status of migration

Swagger generation
1. Install swag library with
`go install github.com/swaggo/swag/cmd/swag@latest`
Optionally 
`echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc`
`source ~/.zshrc`
verify that it installed successfully with
`swag --version`
2. To reflect updates in swagger docs run
`make swag`
3. Run app and check
`http://localhost:8080/swagger/index.html#/health/get_health_check`