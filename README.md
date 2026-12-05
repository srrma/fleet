<div align="center">

# Fleet

**Lightweight server monitoring in a single Go binary — SSH-collected host metrics,
service control, uptime monitors, incidents and alerts. No agent to install,
no database server to run.**

[![Release](https://img.shields.io/github/v/release/srrma/fleet)](https://github.com/srrma/fleet/releases)
[![License](https://img.shields.io/github/license/srrma/fleet)](https://github.com/srrma/fleet/blob/main/LICENSE)
![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)
![Laravel for Go](https://img.shields.io/badge/Laravel%20for%20Go-v0.2.0-FF2D20)

</div>

Fleet is a self-hosted monitoring dashboard rebuilt in [Laravel for Go](https://github.com/laravel/go)
from the original `fleet-hub`. It combines the two things that matter most
from Beszel (host metrics history) and Uptime Kuma (monitors and alerts) —
and collects host data over SSH instead of a per-host agent, so anything you
can SSH into can be monitored and controlled.

## Features

- **Hosts**: CPU, load, memory, swap, disk, network and uptime history for
  every machine, sampled over SSH every 10 seconds.
- **Services**: systemd and Supervisor units auto-discovered per host —
  start, stop, restart, pin, hide, rename, and read logs without leaving
  the dashboard.
- **Apps**: group services across hosts into one card and start/stop them
  together, in order.
- **Monitors**: HTTP, TCP, DNS, TLS-certificate and ping checks with
  expectations, latency history, 24h uptime and heartbeats.
- **Incidents**: opened after 3 consecutive failures (flap damping) or a
  service entering `failed`; resolved on recovery.
- **Alerts**: Discord, Slack, ntfy, Telegram and generic webhooks with
  at-a-glance messages, threshold rules (CPU/memory/disk) and cooldowns.
- **Live & simple**: server-sent events keep the UI current, one SQLite
  file holds everything, one operator account keeps setup trivial.

## Architecture

One process, no moving parts:

- **Hub** — the Go binary serves the API, the React SPA, the collection
  engine (a framework tick, not cron) and SQLite storage.
- **Collection** — over SSH only. A read-only collector script runs on each
  host (`bash -s` over stdin); nothing is installed there.
- **No queue, scheduler or websocket sidecars** — checks, incidents,
  threshold evaluation and pruning all run in the engine tick.

## Getting started

With Docker (builds from source — there is no published image yet):

```bash
git clone https://github.com/srrma/fleet.git
cd fleet
docker compose up -d --build
```

Open http://127.0.0.1:8090 and create the first account. Then add a host
you can SSH into (your `~/.ssh/id_ed25519` is used by default) and watch
the first samples arrive within seconds.

Prefer running the binary directly, or want the full picture first?
See the [installation guide](docs/installation.md).

## Documentation

- [Installation](docs/installation.md) — Docker, binary, first steps, updates, backups
- [Configuration](docs/configuration.md) — every environment variable, `SEED_HOSTS`, `APP_KEY`
- [Hosts, services & apps](docs/hosts-services-apps.md) — SSH collection, service control, grouping
- [Monitors, incidents & alerts](docs/monitors-alerts-incidents.md) — check types, flap damping, channels, thresholds
- [Development](docs/development.md) — running locally, test suites, architecture, releasing

## Supported metrics & monitors

- **Host**: CPU %, load average, memory & swap, disk usage of the root
  (or largest) filesystem, network counters, uptime, OS/kernel/virt/CPU model.
- **Services**: systemd + Supervisor state, sub-state, boot-enabled flag.
- **Monitors**: HTTP (status + body expectations), TCP connect, DNS
  resolution, certificate expiry, ping-from-host.

## Development

```bash
go run . key:generate && go run . migrate   # one-time local setup
npm install
npm run dev                                  # server + Vite hot reload
go test ./... && npm test && npm run check   # Go suites, Vitest, lint/types
```

## Help and discussion

Please search existing issues before opening a new one.

- Bug reports and feature requests: [GitHub issues](https://github.com/srrma/fleet/issues)
- General discussion: [GitHub discussions](https://github.com/srrma/fleet/discussions)

## License

Fleet is MIT-licensed — see [LICENSE](LICENSE). Inspired by
[Beszel](https://github.com/henrygd/beszel) and
[Uptime Kuma](https://github.com/louislam/uptime-kuma); not affiliated
with either.
