PinayConnect monorepo scaffold
==============================

Contents
--------
- backend: Go/Chi API skeleton with JWT, Stripe, GCS stubs, migrations, and WebSocket hub placeholders.
- frontend: Next.js App Router + Tailwind/shadcn-ready skeleton with placeholder pages.
- shared: place shared DTOs/clients when ready.

Quick start
-----------
1) Copy `.env.example` to `.env` (and `backend/.env`/`frontend/.env.local` if desired).  
2) Start Postgres: `docker-compose up -d db`.  
3) Run migrations: `make migrate-up`.  
4) Backend dev: `make run`.  
5) Frontend dev: `make dev`.

Notes
-----
- Handlers are stubs with TODOs; fill in auth, billing, search, messaging, and moderation logic.
- WebSocket hub skeleton lives in `backend/internal/ws`.
- SQL builder/ORM is expected via sqlc; put queries in `backend/internal/db/queries`.
