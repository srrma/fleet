# Fleet

A self-hosted fleet dashboard in one Go binary: host metrics and service
control collected over SSH (Beszel-style), uptime monitors with incidents
and multi-channel alerts (Uptime-Kuma-style). Rebuilt from the original
`fleet-hub` (Node/Fastify + React) on [Laravel for Go](https://github.com/laravel/go)
with SQLite — no agent to install on your hosts, no database server, one
process to run.

## Features

- **Hosts** — CPU, load, memory, swap, disk, network and uptime sampled every
  10s over SSH (a read-only collector script runs remotely; nothing to
  install), plus OS/kernel/virt metadata and sparklines.
- **Services** — systemd and Supervisor units auto-discovered per host with
  state, start/stop/restart over SSH, pinned/hidden/renamed views, and
  journal/supervisor logs.
- **Apps** — group services across hosts into one card (running/partial/
  failed rollup) with group start/stop/restart.
- **Monitors** — HTTP, TCP, DNS, TLS-certificate and ping checks with
  expectations, latency history, 24h uptime, and heartbeats.
- **Incidents** — opened after 3 consecutive check failures (flap damping)
  or a service entering `failed`; resolved on recovery; manual resolve in
  the UI.
- **Alerts** — Discord, Slack, ntfy, Telegram and generic webhooks, with
  at-a-glance down/recovered messages (30-minute re-alert cooldown) and
  CPU/memory/disk threshold rules with per-host cooldowns.
- **Live UI** — server-sent events push host/service/check/incident changes;
  audit log, settings (retention override), command palette, dark/light.

## Quick start (local dev)

Prerequisites: Go 1.27+, Node 22.18+ (or 24.11+), and SSH key access to the
hosts you want to monitor.

```bash
cp .env.example .env
go run . key:generate
go run . migrate
npm install
npm run dev        # Go server (air) + queue worker + Vite, one command
```

Open http://127.0.0.1:8090 and create the first operator account
(setup happens in the browser when no account exists).

For production assets without watchers: `npm run build && go build -o fleet .`
then `./fleet serve`. The binary needs `public/` and `storage/` beside it
(the Docker image arranges exactly that).

## Docker

```bash
docker compose up -d --build
```

Serves on `127.0.0.1:8090`, database at `./data/fleet.db`, your
`~/.ssh/id_ed25519` mounted read-only for host collection. First boot
generates an `APP_KEY` inside the container if you don’t provide one —
that logs everyone out if the container is recreated, so for a stable key:

```bash
docker compose run --rm --entrypoint ./fleet fleet key:generate --show
# put the printed key in your shell env / .env as APP_KEY before `up`
```

## Configuration

All settings are environment variables (see `.env.example`). Server
process variables take precedence over `.env`.

| Variable | Default | Purpose |
|---|---|---|
| `SERVER_HOST` / `SERVER_PORT` | `127.0.0.1` / `8090` | Listen address |
| `DATABASE_URL` | `sqlite:storage/database.sqlite` | SQLite file (e.g. `sqlite:///data/fleet.db` in Docker) |
| `APP_KEY` | — (generated) | Cookie/session encryption; keep stable |
| `SESSION_LIFETIME` | `20160` (14 days, minutes) | Session idle lifetime |
| `SSH_KEY` | `~/.ssh/id_ed25519` | Default private key for hosts (per-host override in UI) |
| `SAMPLE_MS` | `10000` | Host collection interval |
| `CHECK_TICK_MS` | `5000` | Monitor scheduler tick |
| `RETENTION_DAYS` | `14` | Sample retention (overridable in Settings UI) |
| `DASHBOARD_URL` | `https://home.usrarama.eu.org/` | Link included in alert messages |
| `SEED_HOSTS` | — | JSON array of hosts inserted on startup when the hosts table is empty |

## CLI

The binary is its own admin CLI (`./fleet <command>`, or `go run . <command>`):

| Command | Purpose |
|---|---|
| `serve` (default) | Run the server (engine tick included) |
| `passwd [username]` | Set an operator password (prompts; piped stdin works) |
| `seed <file.json>` | Import hosts/checks/apps (idempotent hosts/apps by name) |
| `settings` | Print effective configuration as JSON |
| `migrate [--force]` | Run migrations (`--force` in production) |

## Architecture

Single process, framework ticks instead of cron/queues:

- `collector/` — embedded `collect.sh`, TSV parser, pooled SSH exec
- `engine/` — one-second framework tick driving due collection, due checks,
  incidents (flap damping), threshold evaluation, and pruning
- `checks/` — HTTP/TCP/DNS/cert/ping runners
- `alerts/` — channel senders (Discord/Slack/ntfy/Telegram/webhook), dispatch, threshold cooldowns
- `handlers/` — JSON API resources + view formatters; `handlers/spa` serves the shell
- `events/` — in-memory SSE hub; `routes/api.go` is the versioned-by-convention API under `/api`
- `resources/js/` — React SPA (react-router, react-query), built to `public/build`

## Development

```bash
go test ./...        # Go suites
npm test             # Vitest (lib/ pure logic)
npm run check        # vite-plus lint/format/types
npm run types:check
npm run build        # frontend assets
```

## fleet-hub parity

Rebuilt to feature parity with the Node original: same pages, same API
routes and field names, same collector protocol, same alert formats and
flap-damping behavior. Intentional deltas:

- Error JSON is framework-shaped (`{message, errors}`) instead of
  `{error}`; a bad login is `422` with field errors instead of `401`.
- SSE events are named with direct payloads (the old framing never matched
  its frontend listener).
- Passwords are bcrypt (Laravel Go) — fresh database by design; there is
  no import path from fleet-hub’s scrypt hashes or SQLite file.
- Systemd/Supervisor SSH collection only — no per-host agent (yet).
- PATCH cannot distinguish explicit `null` from absent for
  `key_path`/`display_name`/`host_id`; send `""` to clear instead.

## License

MIT — see [LICENSE.md](LICENSE.md).
