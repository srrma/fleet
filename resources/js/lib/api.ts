export class ApiError extends Error {
    status: number;
    errors: Record<string, string[]> | undefined;
    constructor(message: string, status: number, errors?: Record<string, string[]>) {
        super(message);
        this.status = status;
        this.errors = errors;
    }
}

export function errorText(err: unknown, fallback: string): string {
    if (err instanceof ApiError) return err.message;
    return fallback.endsWith('.') ? fallback : `${fallback}.`;
}

function fieldErrors(body: unknown): Record<string, string[]> | undefined {
    if (!body || typeof body !== 'object') return undefined;
    const errors = (body as Record<string, unknown>).errors;
    if (!errors || typeof errors !== 'object') return undefined;
    const out: Record<string, string[]> = {};
    for (const [field, value] of Object.entries(errors as Record<string, unknown>)) {
        if (Array.isArray(value)) {
            out[field] = value.filter((v): v is string => typeof v === 'string');
        }
    }
    return Object.keys(out).length ? out : undefined;
}

export function errorMessage(body: unknown, status: number): string {
    if (body && typeof body === 'object') {
        const record = body as Record<string, unknown>;
        if (typeof record.error === 'string' && record.error) return record.error;
        if (typeof record.message === 'string' && record.message) {
            if (record.errors && typeof record.errors === 'object') {
                const first = Object.values(record.errors as Record<string, unknown>)[0];
                if (Array.isArray(first) && typeof first[0] === 'string' && first[0]) return first[0];
            }
            return record.message;
        }
    }
    return `request failed (${status})`;
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
    const res = await fetch(path, {
        credentials: 'same-origin',
        headers: init?.body ? { 'content-type': 'application/json' } : undefined,
        ...init,
    });
    const text = await res.text();
    let body: unknown = null;
    if (text) {
        try {
            body = JSON.parse(text);
        } catch {
            body = text;
        }
    }
    if (!res.ok) {
        throw new ApiError(errorMessage(body, res.status), res.status, fieldErrors(body));
    }
    return body as T;
}

export const api = {
    get: <T>(path: string) => request<T>(path),
    post: <T>(path: string, body?: unknown) =>
        request<T>(path, { method: 'POST', body: body === undefined ? undefined : JSON.stringify(body) }),
    patch: <T>(path: string, body?: unknown) =>
        request<T>(path, { method: 'PATCH', body: body === undefined ? undefined : JSON.stringify(body) }),
    del: <T>(path: string) => request<T>(path, { method: 'DELETE' }),
};

export type HostSample = {
    ts: number;
    cpu_pct: number;
    load1: number;
    load5: number;
    load15: number;
    mem_pct: number;
    mem_used: number;
    mem_total: number;
    swap_used: number;
    swap_total: number;
    disk_pct: number;
    disk_used: number;
    disk_total: number;
    net_rx: number;
    net_tx: number;
    uptime_s: number;
};

export type Host = {
    id: number;
    name: string;
    address: string;
    port: number;
    username: string;
    tags: string[];
    notes: string;
    enabled: boolean;
    manager: string;
    os: string | null;
    kernel: string | null;
    virt: string | null;
    cpu_model: string | null;
    cores: number | null;
    mem_total: number | null;
    disk_total: number | null;
    uptime_s: number | null;
    last_ok_at: number | null;
    last_error: string | null;
    status: 'up' | 'down' | 'unknown';
    spark: number[];
    sample: HostSample | null;
};

export type Service = {
    id: number;
    host_id: number;
    host_name?: string;
    manager: string;
    name: string;
    display_name: string | null;
    label: string;
    grp: string;
    hidden: boolean;
    pinned: boolean;
    notes: string;
    state: string;
    sub_state: string;
    enabled: boolean | null;
    updated_at: number;
};

export type App = {
    id: number;
    name: string;
    description: string;
    icon: string;
    url: string;
    services: {
        id: number;
        name: string;
        label: string;
        state: string;
        host_name: string;
        manager: string;
        position: number;
    }[];
    state: 'running' | 'stopped' | 'partial' | 'failed' | 'empty';
};

export type Check = {
    id: number;
    name: string;
    host_id: number | null;
    host_name: string | null;
    type: 'http' | 'tcp' | 'dns' | 'cert' | 'ping';
    target: string;
    method: string;
    expect_status: string;
    expect_body: string;
    interval_s: number;
    timeout_s: number;
    enabled: number;
    grp: string;
    last_run_at: number | null;
    last_ok: boolean | null;
    last_latency_ms: number | null;
    last_detail: string | null;
    uptime: number | null;
    heartbeats?: { ok: number; ts: number }[];
};

export type Incident = {
    id: number;
    check_id: number | null;
    service_id: number | null;
    kind: string;
    cause: string;
    started_at: number;
    resolved_at: number | null;
    state: string;
    check_name: string | null;
    service_name: string | null;
    host_name: string | null;
};

export type Overview = {
    hosts: Host[];
    services: Record<string, number>;
    checks: { total: number; up: number; down: number; list: Check[] };
    incidents: Incident[];
    apps: { id: number; name: string; icon: string; description: string }[];
    activity: { id: number; ts: number; user: string; action: string; target: string; detail: string }[];
    generated_at: number;
};
