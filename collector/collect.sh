#!/bin/bash
# fleet-hub remote collector. Read-only. Emits tab-separated lines.
export LC_ALL=C
set +e

meta() { printf 'meta\t%s\t%s\n' "$1" "$2"; }

meta hostname "$(hostname 2>/dev/null || echo unknown)"
meta kernel "$(uname -r 2>/dev/null)"
meta os "$(grep -m1 '^PRETTY_NAME=' /etc/os-release 2>/dev/null | cut -d= -f2- | tr -d '\"')"
virt="$(systemd-detect-virt 2>/dev/null)"
[ -f /.dockerenv ] && virt="${virt:-docker}"
meta virt "${virt:-none}"
meta cpu_model "$(awk -F': ' '/model name/{print $2; exit}' /proc/cpuinfo 2>/dev/null)"
meta cores "$(nproc 2>/dev/null || grep -c '^processor' /proc/cpuinfo 2>/dev/null)"
meta uptime "$(cut -d. -f1 /proc/uptime 2>/dev/null)"
read -r load1 load5 load15 _rest < /proc/loadavg 2>/dev/null
meta load1 "${load1:-0}"; meta load5 "${load5:-0}"; meta load15 "${load15:-0}"
if [ -r /proc/stat ]; then
  read -r cpu_total cpu_idle < <(awk '/^cpu /{t=0; for(i=2;i<=NF;i++) t+=$i; print t, $5; exit}' /proc/stat)
  meta cpu_total "${cpu_total:-0}"; meta cpu_idle "${cpu_idle:-0}"
fi
meta mem_total "$(awk '/^MemTotal:/{print $2*1024}' /proc/meminfo 2>/dev/null)"
meta mem_avail "$(awk '/^MemAvailable:/{print $2*1024}' /proc/meminfo 2>/dev/null)"
meta swap_total "$(awk '/^SwapTotal:/{print $2*1024}' /proc/meminfo 2>/dev/null)"
meta swap_free "$(awk '/^SwapFree:/{print $2*1024}' /proc/meminfo 2>/dev/null)"
if [ -r /proc/net/dev ]; then
  read -r rx tx < <(awk -F'[: ]+' 'NR>2 && $1!="lo" {r+=$3; t+=$11} END{print r+0, t+0}' /proc/net/dev)
  meta net_rx "${rx:-0}"; meta net_tx "${tx:-0}"
fi
meta ts "$(date +%s)"

df -B1 -P 2>/dev/null | awk 'NR>1 && $2>0 && $6 ~ /^\// && $6 !~ /^\/(sys|proc|dev|run)(\/|$)/ {
  printf "disk\t%s\t%s\t%s\t%s\n", $6, $2, $3, $4
}'

if [ -d /run/systemd/system ] && command -v systemctl >/dev/null 2>&1; then
  meta manager systemd
  systemctl list-unit-files --type=service --no-legend --no-pager 2>/dev/null | while read -r name state rest; do
    case "$name" in *.service) printf 'unitfile\t%s\t%s\n' "$name" "$state" ;; esac
  done
  systemctl list-units --type=service --all --plain --no-legend --no-pager 2>/dev/null | while read -r name _load active sub rest; do
    case "$name" in *.service) printf 'unit\t%s\t%s\t%s\n' "$name" "$active" "$sub" ;; esac
  done
else
  meta manager none
fi

if command -v supervisorctl >/dev/null 2>&1; then
  meta has_supervisor 1
  supervisorctl status 2>/dev/null | awk 'NF>=2 {pid=$4; gsub(/,/,"",pid); print "super\t" $1 "\t" $2 "\t" pid}'
fi

exit 0
