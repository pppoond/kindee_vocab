# Kindee Vocab — Go Clean Architecture Backend

Backend API built with **Go**, **Fiber v2**, and **GORM** following Clean Architecture:

- **Direct PostgreSQL (Supabase Session Pooler)** via `DATABASE_URL` (`PreferSimpleProtocol: true` for PgBouncer/pooler compatibility).
- **Raw SQL (`db.Raw`)** for all `GET` / `SELECT` queries.
- **GORM ORM (`Create`, `Updates`, `Delete`, `OnConflict`)** for all write operations.
- **Supabase Auth & Storage Proxy**: Auth endpoints (`/api/v1/auth/*`) and file uploads (`/api/v1/upload`, `/api/v1/tickets`) call Supabase Auth/Storage from Go and manage `HttpOnly` session cookies (`access_token`, `refresh_token`).

## Project Structure

```
backend/
├── cmd/api/main.go             # Entry point & dependency injection
├── internal/
│   ├── config/                 # Environment configuration
│   ├── database/               # GORM PostgreSQL Session Pooler setup
│   ├── model/                  # GORM & JSON domain models
│   ├── repository/             # Raw SQL (GET) + GORM (Create/Update/Delete)
│   ├── usecase/                # Business logic
│   ├── handler/                # Fiber HTTP handlers
│   ├── middleware/             # Auth & Admin middleware (with auto-refresh)
│   └── router/                 # Route registration
└── pkg/
    ├── response/               # Standard JSON API envelope
    ├── supabase/               # Supabase Auth & Storage HTTP clients
    └── telegram/               # Telegram ticket notification helper
```

## Quick Start

1. Copy `.env.example` to `.env` and fill in your credentials:
   ```bash
   cp .env.example .env
   ```
   - `DATABASE_URL`: Supabase **Session Pooler** URI (port `5432`, e.g. `postgresql://postgres.<ref>:<password>@aws-0-ap-southeast-1.pooler.supabase.com:5432/postgres?sslmode=require`)
   - `SUPABASE_URL` & `SUPABASE_ANON_KEY`: Your Supabase project URL and anon key.
   - `SUPABASE_SERVICE_ROLE_KEY` (optional): Recommended for admin storage deletion.

2. Run the Go backend:
   ```bash
   go run ./cmd/api
   ```

3. In the Next.js root `.env`, set:
   ```env
   NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
   API_URL=http://localhost:8080/api/v1
   ```
   Then run `npm run dev`.
