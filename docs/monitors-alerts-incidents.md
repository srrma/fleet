# Monitors, incidents & alerts

## Monitor types

| Type | Target | Notes |
|---|---|---|
| `http` | Full URL | Method GET/HEAD, redirects followed. Pass when the status matches `expect_status` (comma list, e.g. `200,302`; empty = any 2xx/3xx) and the body contains `expect_body` (if set). |
| `tcp` | `host:port` | Plain connect check. IPv6 `[::1]:443` works. |
| `dns` | Hostname | Resolves (any family); detail lists up to 3 addresses. |
| `cert` | `host[:port]` (default 443) | Passes while the certificate is unexpired. `expect_status` is the warn threshold in days, shown in the detail (`expires in 12d (warn < 14d)`) — warning does not fail the check. Chain verification uses system roots. |
| `ping` | IP or hostname | Runs `ping -c 1` **from the selected host** over SSH, so you can probe tailnet-only addresses. Requires a host. |

Interval 10s–3600s, timeout 2s–60s. Every run stores a sample
(result, latency, detail); retention prunes samples after the configured
retention window. Paused monitors keep their history and stop running
(and stop counting as down).

## Incidents & flap damping

A check failure only becomes an incident after **3 consecutive
failures** — one blip never pages you. The open incident carries the
cause (`"<monitor>: <detail>"`), and recovery resolves it and resets
the streak. A service entering `failed` opens an incident immediately;
returning to `running`/`stopped` resolves it. Manual resolve from the
UI closes an incident without sending a recovery alert.

**Alert cooldown:** after a 🔴 down alert for a target, repeat
down/recover pairs within 30 minutes don't re-alert (the incidents
still open/resolve in the UI). This keeps a flapping service from
emptying your notifications channel.

## Alert channels

Channels are configured with a JSON `config` object. Delivery is
attempted for every **enabled** channel in parallel; each attempt is
recorded in the delivery log (success/failure + error). Test buttons on
each card send a one-off test without recording a delivery-log entry
(the per-channel test does record one).

| Kind | `config` | Payload |
|---|---|---|
| `discord` | `{"url": "<webhook URL>"}` | `{"content": "**<title>**\n<message>"}` |
| `slack` | `{"url": "<webhook URL>"}` | `{"text": "*<title>*\n<message>"}` |
| `ntfy` | `{"url": "https://ntfy.sh/<topic>"}` | `{"title", "message", "priority": 4, "tags": ["warning"]}` |
| `telegram` | `{"url": "https://api.telegram.org/bot<TOKEN>/sendMessage", "chat_id": "<id>"}` | `{"chat_id", "text": "<title>\n<message>"}` (plain text) |
| `webhook` (generic) | `{"url": "<https URL>"}` | `{"title", "message", "source": "fleet", "ts": <unix>}` |

Webhook URLs usually contain secrets — Fleet shows only their host on
channel cards and treats the URL field as a password input in forms.

### Message formats

Down:

```
🔴 web health is down
Target: https://example.com/health
Cause: HTTP 500
Since: 12:03 UTC
Dashboard: https://your-dashboard.example/   (only if DASHBOARD_URL set)
Action: Open the dashboard, then SSH in and check the service (systemctl status / docker ps).
```

Recovered:

```
✅ web health recovered
Down for: 12m (since 12:03 UTC)
Was: HTTP 500
No action needed.
```

## Threshold rules

Rules fire when a host metric crosses a limit: metrics `cpu_pct`,
`mem_pct`, `disk_pct`; operators `>`, `<`, `==` (rounded); threshold
0–100%. After firing, the same rule+host won't fire again until
`cooldown_s` (60s–86400s) elapses. Firing sends
`🟠 <host> <Metric> <value>%` plus the value, threshold, dashboard link
(if configured) and a suggested action.

Known behavior (fleet-hub parity): rules have a `channel_ids` field,
but delivery currently goes to **all enabled channels** — the field is
stored for future per-rule targeting.
