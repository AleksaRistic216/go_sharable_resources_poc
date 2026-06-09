# Shareable Resources POC (Go)

A small, runnable proof-of-concept for sharing resources via opaque tokens,
backed by PostgreSQL. Go port of the original C# sketch.

## Concept

Three unrelated entity kinds — `TradingAccount`, `Portfolio`, `Strategy` —
can each be shared. A share is a `SharedResource` record holding:

- `ID` — a random 128-bit guid; this **is** the share token (the unguessable secret)
- `ResourceType` + `ResourceID` — which entity the share points at
- `ExpiresAtUtc`, `Type` (`public` / `only_registered` / `invite_only`)

The token handed out in a link is just the guid hex. The same entity can have
many independent shares (different guid, expiry and rules), and `id=25` does
**not** collide across types because each share stores its `resource_type`
alongside the id.

## Prerequisites

- Go 1.25+
- Docker (running daemon) — the `scripts/*.sh` talk to the Docker daemon, so run
  them **as a user that has Docker access** (in the `docker` group, or otherwise
  able to run `docker` without error). If your normal user has Docker, just run
  them directly.

## Run

Run these in order, from the repo root, **in the same shell**.

### 1. Start PostgreSQL (run as the user that has Docker)

```bash
./scripts/db-up.sh
```

Starts a `postgres:17` container and prints the `DATABASE_URL` to use. Idempotent
— re-running just starts the existing container.

### 2. Apply the database migrations

```bash
./scripts/migrate.sh
```

Creates the tables by running `psql` **inside** the container (no host psql
client needed). Applies every `migrations/*.sql` in order; safe to re-run.

### 3. Start the app (backend + web UI)

```bash
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/sharingpoc?sslmode=disable'
go run .
```

This POC is **Postgres only** — there is no in-memory mode. If `DATABASE_URL`
is unset it falls back to the local default above; if it cannot connect it exits
with an error telling you to run steps 1–2. On a successful start it logs:

```
store: postgres (postgres://postgres:postgres@localhost:5432/sharingpoc?sslmode=disable)
listening on http://localhost:8080
```

The first log line is the ground truth for which database it is using.

### 4. Verify

Open the web UI at **http://localhost:8080/**, or check from the command line:

```bash
# create a 1-hour public share of portfolio #25 -> returns a token
curl -s -X POST localhost:8080/shares \
  -d '{"resourceType":"portfolio","resourceId":25,"durationSeconds":3600,"type":"public"}'

# resolve a token (use one printed at startup or returned above) -> 200 + entity
curl -s localhost:8080/s/<token>

# list all shares for account #25
curl -s localhost:8080/resources/account/25/shares

# confirm the row really landed in Postgres
docker exec -i sharingpoc-pg psql -U postgres -d sharingpoc \
  -c "SELECT id, resource_type, resource_id, type FROM shared_resources;"
```

## Tear down / reset

```bash
./scripts/db-down.sh            # stop + remove the container (KEEPS the data volume)
./scripts/db-down.sh --purge    # also delete the data volume (wipes all data)
```

> The database files live in a named Docker volume (`sharingpoc-pgdata`), not in
> the container. Deleting the container alone does **not** wipe data — the next
> `db-up.sh` re-mounts the same volume. Use `--purge` for a truly clean slate.

Schema lives in `migrations/`; add new files as `0002_*.sql`, `0003_*.sql` and
`migrate.sh` applies them in order.

## API

| Method & path                         | Purpose                          |
|---------------------------------------|----------------------------------|
| `GET  /`                              | web UI                           |
| `GET  /entities`                      | list shareable entities          |
| `POST /shares`                        | create a share, returns a token  |
| `GET  /s/{token}`                     | resolve a token to its resource  |
| `GET  /resources/{type}/{id}/shares`  | list all shares for a resource   |

Resolve returns `410 Gone` for expired shares and `404` for unknown ones.

## Layout

```
main.go              demo seed + HTTP handlers + Postgres wiring
web/index.html       embedded single-page UI
sharing/types.go     entities, ShareType, SharedResource
sharing/guid.go      128-bit guid with hex JSON marshaling
sharing/service.go   CreateShare, ParseToken
sharing/store.go     Store interface + shared errors/helpers
sharing/postgres.go  Postgres Store implementation (pgx)
migrations/          SQL schema (0001_init.sql)
scripts/             db-up.sh, db-down.sh, migrate.sh
```
