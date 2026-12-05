# Installation

Fleet runs as a single binary plus its `public/` assets folder and a
SQLite database file. There are three supported ways to run it.

## Docker (recommended)

```bash
git clone https://github.com/srrma/fleet.git
cd fleet
docker compose up -d --build
```

- Serves on `127.0.0.1:8090` (loopback only — put it behind your usual
  reverse proxy / tailnet ingress).
- Data persists in `./data/fleet.db` on the host.
- Your `~/.ssh/id_ed25519` is mounted read-only at `/keys/id_ed25519` for
  host collection. If your key lives elsewhere, adjust the volume and
  `SSH_KEY` in `docker-compose.yml`.
- On first boot the entrypoint generates an `APP_KEY` into the container's
  `.env`, runs migrations, then serves. Recreating the container generates
  a *new* key, which logs everyone out. For a stable key, generate one and
  pass it in:

  ```bash
  docker compose run --rm --entrypoint ./fleet fleet key:generate --show
  APP_KEY=base64:... docker compose up -d
  ```

### Updating

```bash
git pull
docker compose up -d --build   # entrypoint re-runs migrations
```

### Backup & uninstall

The database is the whole state (accounts, hosts, samples, alerts).
Back up `./data/` while the container is stopped (or just copy the file —
SQLite WAL is checkpointed on clean shutdown). Uninstalling is
`docker compose down` plus deleting `./data/` and the checkout.

## Binary (no Docker)

Prerequisites: Go 1.27+ and Node 22.18+ (or 24.11+) to build.

```bash
git clone https://github.com/srrma/fleet.git
cd fleet
npm ci
npm run build        # frontend assets into public/build
go build -o fleet .
./fleet key:generate --show   # note the key, then:
cp .env.example .env          # set APP_KEY (and anything else) in .env
./fleet migrate --force
./fleet serve
```

The binary expects `public/` and `storage/` next to it (as in this repo
layout) and reads `.env` from the directory it starts in. Run it under
systemd/a real process manager in production, e.g.:

```ini
[Service]
WorkingDirectory=/opt/fleet
ExecStart=/opt/fleet/fleet serve
Restart=always
Environment=SERVER_HOST=0.0.0.0
Environment=SERVER_PORT=8090
```

## Local development

See [development.md](development.md). Short version: `npm run dev` after
`cp .env.example .env && go run . key:generate && go run . migrate`.

## First steps

1. Open the dashboard and create the first account (setup screen shows
   only while no user exists).
2. **Hosts → Add host**: name (letters/digits/hyphens), address, SSH user.
   Collection starts immediately; the first sample has CPU 0% (CPU is a
   delta between samples).
3. Open the host to see metrics, charts and discovered services.
4. **Monitors → Add monitor**: e.g. an HTTP check on your dashboard URL.
   Use **Run now** to verify before relying on the schedule.
5. **Alerts → Add channel**, then **Test** it. Incidents only notify once
   a channel exists and is enabled.

## Troubleshooting

- **Port already in use** — change `SERVER_PORT` (or the compose port mapping).
- **Host shows an error / never collects** — open the host, use
  **Test SSH**, and check `last_error`. Most often: wrong user, key not
  authorized for that user, or the host is only reachable over your tailnet.
- **Service start/stop fails** — systemd actions run via `sudo -n
  systemctl`, so the SSH user needs passwordless sudo for systemctl
  (or root SSH). Logs fall back from `sudo journalctl` to plain
  `journalctl` automatically.
- **Everyone got logged out** — `APP_KEY` changed (new container without a
  pinned key). Pin one as above.
- **Database locked / slow** — Fleet is designed for small fleets; if you
  scale to hundreds of hosts at a 1s sample interval, raise `SAMPLE_MS`.
