# Development

## Prerequisites

- Go 1.27+
- Node 22.18+ (or 24.11+) — check `engines` in `package.json`
- SSH access to a spare host if you want to test collection end-to-end
  (the test suites use in-process fakes instead)

## Setup & running

```bash
cp .env.example .env
go run . key:generate
go run . migrate
npm install
npm run dev
```

`npm run dev` starts the Go server under Air (auto-restart on `.go`
changes), a queue worker, and Vite. Fleet has no queued jobs yet, so
the queue worker simply idles — you can equally run the two halves
yourself: `npm run dev:vite` in one terminal, `go run . serve` in the
other. Either way the UI is at http://127.0.0.1:8090; Vite serves hot
assets into the Go-rendered shell, and `/api` calls go straight to Go.
Opening the Vite port directly also works — `/api` is proxied to
`127.0.0.1:8090`.

## Test suites

```bash
go test ./...        # Go: collector parser + real in-process SSH server,
                     # checks runners, engine (fake SSH host), HTTP features
npm test             # Vitest: lib/ pure logic (format, api errors, query keys)
npm run check        # vite-plus lint + format + typecheck (denyWarnings)
npm run types:check  # tsc alone
npm run build        # production assets into public/build
```

Go feature tests run against per-test in-memory SQLite
(`RefreshDatabase`) and need no services running. Frontend tests cover
`resources/js/lib/` only — put new pure helpers there when you want
coverage.

## Architecture map

| Package | Responsibility |
|---|---|
| `bootstrap/` | App options: routes, middleware, drivers, ticks, services wiring |
| `collector/` | Embedded `collect.sh`, TSV snapshot parser, pooled SSH exec |
| `engine/` | Background tick: collection, due checks, incidents, thresholds, pruning |
| `checks/` | Monitor runners (http/tcp/dns/cert/ping) |
| `alerts/` | Channel senders, parallel dispatch, threshold cooldowns |
| `actions/` | Shared domain actions (audit log, SSH service actions, seeding) |
| `handlers/` | Resource handlers + `handlers/format` view builders; `handlers/spa` serves the shell |
| `events/` | In-memory SSE hub (bounded subscriber channels) |
| `models/`, `database/` | Plain-struct models, forward-only migrations, factories/seeders |
| `resources/js/` | React SPA (react-router + react-query + Tailwind), `lib/` holds api/live/format/query helpers |

## Conventions worth knowing

- **Migrations are forward-only.** Generate new ones with
  `go run . make:migration create_<table>_table`; never edit a migration
  that has shipped (fresh local DBs can use `migrate:fresh`).
- **Handlers are thin and resource-oriented** (`handlers/<resource>`,
  `Index/Show/Create/Update/Destroy`); reusable multi-step operations go
  in `actions/`, formatting in `handlers/format`.
- **Time** comes from `date.Now(ctx)` in app code so tests can travel;
  latency measurement uses the monotonic clock.
- **The engine tick** runs every second in server processes only and
  decides internally what's due — tests call `client.Tick("engine")` or
  the engine methods directly, never the scheduler.
- **Consult the bundled framework docs** before using an API:
  `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` prints
  the docs dir for the pinned `go.laravel.com` version. Never guess
  Laravel-for-Go APIs from PHP Laravel or other Go frameworks.

## Releasing

1. `go test ./... && npm test && npm run check && npm run build`
2. `docker build .` sanity check (or run the compose stack once)
3. Merge to `main`, then tag: `git tag -a vX.Y.Z -m "Fleet vX.Y.Z …"`
4. Push branch + tag; update the GitHub release notes from the tag.
