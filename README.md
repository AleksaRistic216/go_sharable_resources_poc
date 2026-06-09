# Shareable Resources POC (Go)

A small, runnable proof-of-concept for sharing resources via opaque tokens,
backed by an in-memory database. Go port of the original C# sketch.

## Concept

Three unrelated entity kinds — `TradingAccount`, `Portfolio`, `Strategy` —
can each be shared. A share is a `SharedResource` record holding:

- `ID` — a random 128-bit guid (the unguessable secret of the token)
- `Resource` — `sha256("<type>:<id>")`, a fixed-length, type-agnostic key
- `ResourceType` + `ResourceID` — stored so the entity can be resolved
  without brute-forcing the hash
- `ExpiresAtUtc`, `Type` (`public` / `only_registered` / `invite_only`)

The token handed out in a link is `"<guid-hex>.<resource-hash>"`.

The same entity can have many independent shares (different guid, expiry and
rules), and `id=25` does **not** collide across types because
`sha256("account:25")`, `sha256("portfolio:25")` and `sha256("strategy:25")`
all differ.

> Security note: the hash only obscures the value in storage — `"account:25"`
> has tiny entropy and is brute-forceable. The real security is the random
> guid, not the hash.

## Run

```bash
go run .
```

On start it seeds the demo entities, prints four example tokens, then serves an
HTTP API on `:8080` with a small web UI at `/`.

## Storage

The store is chosen at startup by the `DATABASE_URL` env var:

- **unset** → in-memory store (data lost on exit)
- **set** → Postgres store (data persists)

### Using Postgres (Docker)

```bash
./scripts/db-up.sh      # start a postgres:17 container, prints the DATABASE_URL
./scripts/migrate.sh    # apply migrations/*.sql (runs psql inside the container)

export DATABASE_URL='postgres://postgres:postgres@localhost:5432/sharingpoc?sslmode=disable'
go run .                # logs "store: postgres"
```

Tear down with `./scripts/db-down.sh` (add `--purge` to also drop the data
volume). Schema lives in `migrations/`; add new files as `0002_*.sql`, `0003_*.sql`
— `migrate.sh` applies them in order and every statement is `IF NOT EXISTS`,
so re-running is safe.

## API

| Method & path                         | Purpose                          |
|---------------------------------------|----------------------------------|
| `POST /shares`                        | create a share, returns a token  |
| `GET  /s/{token}`                     | resolve a token to its resource  |
| `GET  /resources/{type}/{id}/shares`  | list all shares for a resource   |

```bash
# create a 1-hour public share of portfolio #25
curl -s -X POST localhost:8080/shares \
  -d '{"resourceType":"portfolio","resourceId":25,"durationSeconds":3600,"type":"public"}'

# open a token (use one printed at startup or returned above)
curl -s localhost:8080/s/<token>

# all shares pointing at account #25
curl -s localhost:8080/resources/account/25/shares
```

Resolve returns `410 Gone` for expired shares, `404` for unknown ones, and
`403` if a valid guid is paired with a mismatched resource hash.

## Layout

```
main.go              demo seed + HTTP handlers + store selection
web/index.html       embedded single-page UI
sharing/types.go     entities, ShareType, SharedResource
sharing/guid.go      128-bit guid with hex JSON marshaling
sharing/service.go   BuildResourceKey, CreateShare, ParseToken
sharing/store.go     Store interface + shared errors/helpers
sharing/memstore.go  in-memory Store implementation
sharing/postgres.go  Postgres Store implementation (pgx)
migrations/          SQL schema (0001_init.sql)
scripts/             db-up.sh, db-down.sh, migrate.sh
```
