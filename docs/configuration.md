# Configuration

Everything is configured through environment variables. Values in the
process environment win over `.env`. See `.env.example` for the template.

## Server & storage

| Variable | Default | Notes |
|---|---|---|
| `SERVER_HOST` / `SERVER_PORT` | `127.0.0.1` / `8090` | Listen address. In Docker these are set for you. |
| `APP_ENV` / `APP_DEBUG` | `local` / `true` | Set `production` / `false` when deploying. Debug mode exposes error details — never in production. |
| `APP_KEY` | generated on first boot | Encrypts cookies/sessions. Losing or rotating it logs everyone out. |
| `APP_URL` | `http://127.0.0.1:8090` | Public URL of the dashboard (used in generated links). |
| `DATABASE_URL` | `sqlite:storage/database.sqlite` | SQLite path, relative to the app dir, or absolute as `sqlite:///data/fleet.db`. The file (and WAL sidecars) live under this path — back it up. |
| `SESSION_LIFETIME` | `20160` | Idle session lifetime in minutes (14 days). |

## Collection & checks

| Variable | Default | Notes |
|---|---|---|
| `SSH_KEY` | `~/.ssh/id_ed25519` | Default private key for all hosts; per-host override in the UI. `~/` expands to your home directory. |
| `SAMPLE_MS` | `10000` | Host collection interval. A host counts as `up` for 3× this long (min 45s) after its last successful sample. |
| `CHECK_TICK_MS` | `5000` | How often due monitors are evaluated. Individual monitors then run on their own `interval_s`. |
| `RETENTION_DAYS` | `14` | Days of samples/alert events kept (pruned hourly). Can be overridden in **Settings**; the stored value wins. Incidents are never pruned. |
| `DASHBOARD_URL` | _(empty)_ | Link included in alert messages. Leave empty to omit the line. |
| `SEED_HOSTS` | _(empty)_ | See below. |

## Seeding hosts at startup

`SEED_HOSTS` is a JSON array inserted on boot **only when the hosts table
is empty** (handy for container first-boot provisioning):

```bash
SEED_HOSTS='[{"name":"edge-1","address":"100.64.0.10","username":"deploy","tags":"edge"}]'
```

Each entry: `name` (required), `address` (required), `username`
(required), optional `port` (22), `key_path`, `tags`, `notes`. Invalid
JSON is logged and ignored; seeding never blocks startup.

For larger imports (hosts + checks + apps), use the CLI instead:
`./fleet seed <file.json>` — see `fleet seed --help` for the format
(`hosts`, `checks` with optional `host` name, `apps` with `services`
as `"host/unit"` or bare unit names).
