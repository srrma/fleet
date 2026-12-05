export function bytes(n: number | null | undefined, digits = 1): string {
    if (n === null || n === undefined || !Number.isFinite(n)) return '—';
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    let value = Math.abs(n);
    let i = 0;
    while (value >= 1024 && i < units.length - 1) {
        value /= 1024;
        i++;
    }
    const fixed = value >= 100 || i === 0 ? 0 : digits;
    return `${value.toFixed(fixed)} ${units[i]}`;
}

export function pct(used: number, total: number): number {
    if (!total) return 0;
    return Math.round((used / total) * 1000) / 10;
}

export function uptime(seconds: number | null | undefined): string {
    if (!seconds || seconds < 0) return '—';
    const d = Math.floor(seconds / 86400);
    const h = Math.floor((seconds % 86400) / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    if (d > 0) return `${d}d ${h}h`;
    if (h > 0) return `${h}h ${m}m`;
    return `${m}m`;
}

export function ago(ts: number | null | undefined): string {
    if (!ts) return 'never';
    const delta = Math.max(0, Math.floor(Date.now() / 1000) - ts);
    if (delta < 10) return 'just now';
    if (delta < 60) return `${delta}s ago`;
    if (delta < 3600) return `${Math.floor(delta / 60)}m ago`;
    if (delta < 86400) return `${Math.floor(delta / 3600)}h ago`;
    return `${Math.floor(delta / 86400)}d ago`;
}

export function clock(ts: number | null | undefined): string {
    if (!ts) return '—';
    return new Date(ts * 1000).toLocaleString(undefined, {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });
}

export function duration(seconds: number): string {
    if (seconds < 60) return `${seconds}s`;
    if (seconds < 3600) return `${Math.round(seconds / 60)}m`;
    if (seconds < 86400) return `${(seconds / 3600).toFixed(1)}h`;
    return `${(seconds / 86400).toFixed(1)}d`;
}

export function stateTone(state: string): 'up' | 'down' | 'warn' | 'idle' {
    if (state === 'running' || state === 'up' || state === 'active') return 'up';
    if (state === 'failed') return 'down';
    if (state === 'starting' || state === 'stopping' || state === 'partial') return 'warn';
    return 'idle';
}

export function statusLabel(status: string): string {
    const labels: Record<string, string> = {
        up: 'Up',
        down: 'Down',
        unknown: 'Unknown',
        running: 'Running',
        stopped: 'Stopped',
        failed: 'Failed',
        starting: 'Starting',
        stopping: 'Stopping',
        pending: 'Pending',
        paused: 'Paused',
        idle: 'Idle',
        partial: 'Partial',
        empty: 'Empty',
        enabled: 'Enabled',
        disabled: 'Disabled',
        active: 'Active',
        inactive: 'Inactive',
    };
    return labels[status] ?? status.charAt(0).toUpperCase() + status.slice(1);
}

export function countLabel(n: number, singular: string, plural?: string): string {
    return `${n} ${n === 1 ? singular : (plural ?? `${singular}s`)}`;
}

export function msLabel(v: number | null | undefined): string {
    if (v === null || v === undefined || !Number.isFinite(v)) return '—';
    return `${Math.round(v)} ms`;
}
