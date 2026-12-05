# Hosts, services & apps

## How collection works

Fleet collects over SSH — there is no agent to install. Every sample
interval it opens the pooled SSH connection for a host and runs an
embedded, read-only shell script (`collector/collect.sh`) via `bash -s`.
The script reports OS/kernel/virt/CPU model, core count, load, memory,
swap, disk usage, network counters, uptime, systemd units (state +
boot-enabled) and Supervisor programs. CPU % is computed from the delta
between consecutive `/proc/stat` totals, so the first sample after a
restart reads 0%.

Host SSH settings are name, address, port, username and an optional key
path (defaults to the server's `SSH_KEY`). Host names must be letters,
digits and hyphens. Use a dedicated monitoring user with a restricted
key if you can; the collector itself only reads system files and runs
`systemctl list-*`/`supervisorctl status`.

## Services

Discovered units are synced on every collection: new units appear,
vanished units are removed, state changes are sampled and broadcast,
and a service entering `failed` opens an incident (see
[monitors & alerts](monitors-alerts-incidents.md)).

Systemd → Fleet states: `active→running`, `failed→failed`,
`activating→starting`, `deactivating→stopping`, `inactive→stopped`.
Supervisor: `RUNNING`, `STARTING`, `STOPPING`, `STOPPED`,
`FATAL/BACKOFF/EXITED→failed`.

Well-known plumbing units (systemd-journald, dbus, cron timers, cloud
agents, …) are auto-hidden so your service list shows *your* services.
You can pin, hide, rename (`display_name`) and annotate any service;
those choices survive re-collection.

**Actions** (start/stop/restart) run over SSH: `sudo -n systemctl …`
for systemd (needs passwordless sudo for systemctl, or a root SSH user)
and `supervisorctl …` for Supervisor. Unit names are validated before
use. **Logs** run `journalctl -u <unit>` (sudo first, plain fallback) or
`supervisorctl tail`, newest last.

## Apps

An app groups services — possibly across hosts — into one card with a
rolled-up state (`running` only when all run, `failed` if any failed,
`partial` if some run). Group actions run in list order for
start/restart and in **reverse** order for stop, then affected hosts are
re-collected. Apps can carry an icon and a URL that opens the service
(http/https only).
