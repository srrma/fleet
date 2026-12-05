import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { QueryError } from '@/components/query-error';
import { useAddParam } from '@/lib/use-add-param';
import { queryKeys, useRefresh } from '@/lib/query';
import { RelTime } from '@/components/rel-time';
import { Loader2, MoreHorizontal, Pencil, Play, Plus, Radar, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { api, type Check, type Host, errorText } from '@/lib/api';
import { PageHeader } from '@/components/layout';
import {
    Badge,
    Button,
    Card,
    DropdownMenu,
    DropdownMenuTrigger,
    Empty,
    Field,
    Input,
    MenuContent,
    MenuItem,
    MenuSeparator,
    Modal,
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
    StatusBadge,
    Switch,
} from '@/components/ui';
import { UptimeBars } from '@/components/charts';
import { msLabel } from '@/lib/format';

const typeTone: Record<string, 'accent' | 'outline' | 'warn' | 'idle'> = {
    http: 'accent',
    tcp: 'outline',
    dns: 'idle',
    cert: 'warn',
    ping: 'accent',
};

export function MonitorsPage() {
    const [formOpen, setFormOpen] = useState(false);
    const [editing, setEditing] = useState<Check | null>(null);
    const [deleting, setDeleting] = useState<Check | null>(null);
    const [removing, setRemoving] = useState(false);
    const [busyId, setBusyId] = useState<number | null>(null);

    const { data, isLoading, isError, error, refetch } = useQuery({
        queryKey: queryKeys.checks,
        queryFn: () => api.get<{ checks: Check[] }>('/api/checks'),
        refetchInterval: 15000,
    });

    useAddParam(() => {
        setEditing(null);
        setFormOpen(true);
    });

    const refresh = useRefresh([queryKeys.checks, queryKeys.overview]);

    const run = async (check: Check) => {
        setBusyId(check.id);
        const toastId = toast.loading(`Running ${check.name}…`);
        try {
            const result = await api.post<{ ok: boolean; latencyMs: number | null; detail: string }>(
                `/api/checks/${check.id}/run`,
            );
            if (result.ok) toast.success(`${check.name} · ${msLabel(result.latencyMs)}`, { id: toastId });
            else toast.error(`${check.name} · ${result.detail}`, { id: toastId });
            setTimeout(refresh, 500);
        } catch (err) {
            toast.error(errorText(err, 'Monitor failed'), { id: toastId });
        } finally {
            setBusyId(null);
        }
    };

    const toggle = async (check: Check, enabled: boolean) => {
        try {
            await api.patch(`/api/checks/${check.id}`, { enabled });
            refresh();
        } catch (err) {
            toast.error(errorText(err, 'Update failed'));
        }
    };

    const remove = async () => {
        if (!deleting) return;
        setRemoving(true);
        try {
            await api.del(`/api/checks/${deleting.id}`);
            toast.success(`Deleted ${deleting.name}`);
            setDeleting(null);
            refresh();
        } catch (err) {
            toast.error(errorText(err, 'Could not delete monitor.'));
        } finally {
            setRemoving(false);
        }
    };

    const checks = data?.checks ?? [];

    if (isError) {
        return (
            <div>
                <PageHeader title="Monitors" />
                <QueryError
                    message={error instanceof Error ? error.message : undefined}
                    onRetry={() => void refetch()}
                />
            </div>
        );
    }

    return (
        <div>
            <PageHeader
                title="Monitors"

                actions={
                    <Button
                        variant="primary"
                        size="sm"
                        onClick={() => {
                            setEditing(null);
                            setFormOpen(true);
                        }}
                    >
                        <Plus className="size-3.5" /> Add monitor
                    </Button>
                }
            />

            {isLoading ? (
                <div className="grid gap-3 md:grid-cols-2">
                    {Array.from({ length: 4 }).map((_, i) => (
                        <div key={i} className="skeleton h-[150px] rounded-xl" />
                    ))}
                </div>
            ) : checks.length === 0 ? (
                <Card>
                    <Empty
                        icon={<Radar />}
                        title="No monitors yet"
                        body="Check HTTP endpoints, TCP ports, DNS records or certificate expiry."
                        action={
                            <Button variant="primary" size="sm" onClick={() => setFormOpen(true)}>
                                <Plus className="size-3.5" /> Add monitor
                            </Button>
                        }
                    />
                </Card>
            ) : (
                <div className="grid gap-3 md:grid-cols-2">
                    {checks.map((check) => (
                        <Card key={check.id} className="p-4">
                            <div className="flex items-start gap-2.5">
                                <div className="min-w-0 flex-1">
                                    <div className="flex items-center gap-2">
                                        <span className="truncate text-[12.5px] font-medium" title={check.name}>
                                            {check.name}
                                        </span>
                                        <Badge tone={typeTone[check.type]}>{check.type}</Badge>
                                        {check.enabled ? (
                                            <StatusBadge
                                                tone={
                                                    check.last_ok === true
                                                        ? 'up'
                                                        : check.last_ok === false
                                                          ? 'down'
                                                          : 'idle'
                                                }
                                            >
                                                {check.last_ok === true
                                                    ? 'Up'
                                                    : check.last_ok === false
                                                      ? 'Down'
                                                      : 'Pending'}
                                            </StatusBadge>
                                        ) : (
                                            <Badge tone="outline">Paused</Badge>
                                        )}
                                    </div>
                                    <div
                                        className="mt-0.5 truncate font-mono text-[10px] text-muted-foreground"
                                        title={check.target}
                                    >
                                        {check.target}
                                    </div>
                                </div>
                                <Switch
                                    checked={!!check.enabled}
                                    onCheckedChange={(value) => toggle(check, value)}
                                    aria-label={`Enable ${check.name}`}
                                />
                                <DropdownMenu>
                                    <DropdownMenuTrigger asChild>
                                        <Button variant="ghost" size="icon" aria-label={`Actions for ${check.name}`}>
                                            <MoreHorizontal className="size-4" />
                                        </Button>
                                    </DropdownMenuTrigger>
                                    <MenuContent>
                                        <MenuItem disabled={busyId === check.id} onSelect={() => run(check)}>
                                            {busyId === check.id ? (
                                                <Loader2 className="size-3.5 animate-spin" />
                                            ) : (
                                                <Play />
                                            )}{' '}
                                            Run now
                                        </MenuItem>
                                        <MenuItem
                                            onSelect={() => {
                                                setEditing(check);
                                                setFormOpen(true);
                                            }}
                                        >
                                            <Pencil /> Edit
                                        </MenuItem>
                                        <MenuSeparator />
                                        <MenuItem danger onSelect={() => setDeleting(check)}>
                                            <Trash2 /> Delete
                                        </MenuItem>
                                    </MenuContent>
                                </DropdownMenu>
                            </div>

                            <div className="mt-3.5 flex items-end justify-between gap-3">
                                <div>
                                    <div className="tabular text-[20px] font-semibold leading-none tracking-[-0.03em]">
                                        {check.uptime === null ? '—' : `${check.uptime.toFixed(1)}%`}
                                    </div>
                                    <div className="mt-1 text-[10px] text-muted-foreground">24h uptime</div>
                                </div>
                                <div className="w-[45%]">
                                    <UptimeBars samples={check.heartbeats ?? []} />
                                </div>
                            </div>

                            <div className="mt-3 flex items-center justify-between border-t border-border pt-2 text-[10px] text-muted-foreground">
                                <span>
                                    {msLabel(check.last_latency_ms)} · every {check.interval_s}s
                                </span>
                                <span>{check.last_run_at ? <RelTime ts={check.last_run_at} /> : 'never run'}</span>
                            </div>
                            {check.last_ok === false && check.last_detail ? (
                                <p className="mt-2 line-clamp-2 rounded-md bg-danger-soft px-2 py-1 text-[10px] leading-relaxed text-danger">
                                    {check.last_detail}
                                </p>
                            ) : null}
                        </Card>
                    ))}
                </div>
            )}

            {formOpen ? (
                <CheckFormModal
                    check={editing}
                    onClose={() => setFormOpen(false)}
                    onSaved={() => {
                        setFormOpen(false);
                        refresh();
                    }}
                />
            ) : null}

            <Modal
                open={!!deleting}
                onOpenChange={(open) => !open && setDeleting(null)}
                title={`Delete ${deleting?.name ?? 'monitor'}?`}
                description="Past results are kept until retention clears them."
                footer={
                    <>
                        <Button onClick={() => setDeleting(null)}>Cancel</Button>
                        <Button variant="danger" onClick={remove} disabled={removing}>
                            {removing ? <Loader2 className="size-3.5 animate-spin" /> : <Trash2 className="size-3.5" />}{' '}
                            Delete
                        </Button>
                    </>
                }
            >
                <p className="text-[12px] text-muted-foreground">You can add the monitor again at any time.</p>
            </Modal>
        </div>
    );
}

function CheckFormModal({
    check,
    onClose,
    onSaved,
}: {
    check: Check | null;
    onClose: () => void;
    onSaved: () => void;
}) {
    const { data: hosts } = useQuery({
        queryKey: queryKeys.hosts,
        queryFn: () => api.get<{ hosts: Host[] }>('/api/hosts'),
    });
    const [draft, setDraft] = useState({
        name: check?.name ?? '',
        type: check?.type ?? 'http',
        target: check?.target ?? '',
        host_id: check?.host_id ?? (null as number | null),
        method: check?.method ?? 'GET',
        expect_status: check?.expect_status ?? '',
        expect_body: check?.expect_body ?? '',
        interval_s: check?.interval_s ?? 60,
        timeout_s: check?.timeout_s ?? 8,
        enabled: check ? !!check.enabled : true,
    });
    const [error, setError] = useState<string | null>(null);
    const [busy, setBusy] = useState(false);

    const hints: Record<string, string> = {
        http: 'Full URL, e.g. https://example.com/health',
        tcp: 'host:port, e.g. 100.90.53.104:5432',
        dns: 'Record name, e.g. example.com',
        cert: 'host:443 (defaults to 443)',
        ping: 'IP or hostname reached from the selected host',
    };

    const submit = async (event: React.FormEvent) => {
        event.preventDefault();
        setError(null);
        setBusy(true);
        try {
            const payload = {
                ...draft,
                host_id: draft.type === 'ping' ? draft.host_id : null,
                expect_body: draft.type === 'http' ? draft.expect_body : '',
                expect_status: draft.type === 'http' || draft.type === 'cert' ? draft.expect_status : '',
                method: draft.type === 'http' ? draft.method : 'GET',
            };
            if (check) await api.patch(`/api/checks/${check.id}`, payload);
            else await api.post('/api/checks', payload);
            toast.success(check ? 'Monitor updated' : 'Monitor created');
            onSaved();
        } catch (err) {
            setError(errorText(err, 'Could not save monitor.'));
        } finally {
            setBusy(false);
        }
    };

    const [initialDraft] = useState(() => draft);
    const [confirmDiscard, setConfirmDiscard] = useState(false);
    const isDirty = () => JSON.stringify(draft) !== JSON.stringify(initialDraft);
    const requestClose = () => {
        if (busy) return;
        if (isDirty()) setConfirmDiscard(true);
        else onClose();
    };

    const discardModal = (
        <Modal
            open={confirmDiscard}
            onOpenChange={(open) => !open && setConfirmDiscard(false)}
            title="Discard changes?"
            description="Your edits will be lost."
            footer={
                <>
                    <Button onClick={() => setConfirmDiscard(false)}>Keep editing</Button>
                    <Button
                        variant="danger"
                        onClick={() => {
                            setConfirmDiscard(false);
                            onClose();
                        }}
                    >
                        Discard
                    </Button>
                </>
            }
        >
            <p className="text-[12px] text-muted-foreground">You have unsaved changes in this form.</p>
        </Modal>
    );

    return (
        <>
            <Modal
                open
                onOpenChange={(open) => {
                    if (!open) requestClose();
                }}
                title={check ? `Edit ${check.name}` : 'Add monitor'}
                description="How this monitor checks its target."

                wide
                footer={
                    <>
                        <Button onClick={requestClose}>Cancel</Button>
                        <Button variant="primary" form="check-form" type="submit" disabled={busy}>
                            {busy ? <Loader2 className="size-4 animate-spin" /> : null}
                            {check ? 'Save changes' : 'Add monitor'}
                        </Button>
                    </>
                }
            >
                <form id="check-form" onSubmit={submit} className="grid gap-3.5">
                    <div className="grid grid-cols-[1fr_130px] gap-3">
                        <Field label="Name" required>
                            <Input
                                value={draft.name}
                                onChange={(e) => setDraft({ ...draft, name: e.target.value })}
                                placeholder="Public site"
                                required
                            />
                        </Field>
                        <Field label="Type" required>
                            <Select
                                value={draft.type}
                                onValueChange={(v) => setDraft({ ...draft, type: v as Check['type'] })}
                            >
                                <SelectTrigger aria-label="Check type">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    {['http', 'tcp', 'dns', 'cert', 'ping'].map((t) => (
                                        <SelectItem key={t} value={t}>
                                            {t}
                                        </SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                        </Field>
                    </div>
                    <Field label="Target" hint={hints[draft.type]} required>
                        <Input
                            value={draft.target}
                            onChange={(e) => setDraft({ ...draft, target: e.target.value })}
                            required
                        />
                    </Field>

                    {draft.type === 'ping' ? (
                        <Field label="Run ping from host">
                            <Select
                                value={draft.host_id ? String(draft.host_id) : ''}
                                onValueChange={(v) => setDraft({ ...draft, host_id: v ? Number(v) : null })}
                                required
                            >
                                <SelectTrigger aria-label="Run ping from host">
                                    <SelectValue placeholder="Select a host…" />
                                </SelectTrigger>
                                <SelectContent>
                                    {(hosts?.hosts ?? []).map((h) => (
                                        <SelectItem key={h.id} value={String(h.id)}>
                                            {h.name} · {h.address}
                                        </SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                        </Field>
                    ) : null}

                    {draft.type === 'http' ? (
                        <>
                            <div className="grid grid-cols-[120px_1fr] gap-3">
                                <Field label="Method">
                                    <Select
                                        value={draft.method}
                                        onValueChange={(v) => setDraft({ ...draft, method: v })}
                                    >
                                        <SelectTrigger aria-label="Method">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectItem value="GET">GET</SelectItem>
                                            <SelectItem value="HEAD">HEAD</SelectItem>
                                        </SelectContent>
                                    </Select>
                                </Field>
                                <Field label="Accepted statuses" hint="Comma separated. Blank accepts 2xx and 3xx.">
                                    <Input
                                        value={draft.expect_status}
                                        onChange={(e) => setDraft({ ...draft, expect_status: e.target.value })}
                                        placeholder="200, 204"
                                    />
                                </Field>
                            </div>
                            <Field label="Response must contain">
                                <Input
                                    value={draft.expect_body}
                                    onChange={(e) => setDraft({ ...draft, expect_body: e.target.value })}
                                    placeholder="ok"
                                />
                            </Field>
                        </>
                    ) : null}

                    {draft.type === 'cert' ? (
                        <Field label="Warn when fewer than" hint="Days before expiry. Shown in the check detail.">
                            <Input
                                value={draft.expect_status}
                                onChange={(e) => setDraft({ ...draft, expect_status: e.target.value })}
                                placeholder="14"
                            />
                        </Field>
                    ) : null}

                    <div className="grid grid-cols-2 gap-3">
                        <Field label="Interval (seconds)">
                            <Input
                                type="number"
                                min={10}
                                max={3600}
                                value={draft.interval_s || ''}
                                onChange={(e) => setDraft({ ...draft, interval_s: Number(e.target.value) })}
                            />
                        </Field>
                        <Field label="Timeout (seconds)">
                            <Input
                                type="number"
                                min={2}
                                max={60}
                                value={draft.timeout_s || ''}
                                onChange={(e) => setDraft({ ...draft, timeout_s: Number(e.target.value) })}
                            />
                        </Field>
                    </div>

                    <div className="flex items-center justify-between rounded-lg border border-border px-3 py-2">
                        <div>
                            <div className="text-[12px] font-medium">Enabled</div>
                            <div className="text-[10.5px] text-muted-foreground">
                                Paused monitors keep their history.
                            </div>
                        </div>
                        <Switch
                            aria-label="Enabled"
                            checked={draft.enabled}
                            onCheckedChange={(enabled) => setDraft({ ...draft, enabled })}
                        />
                    </div>

                    {error ? (
                        <p
                            role="alert"
                            className="rounded-lg border border-danger/20 bg-danger-soft px-3 py-2 text-[11.5px] text-danger-fg"
                        >
                            {error}
                        </p>
                    ) : null}
                </form>
            </Modal>
            {discardModal}
        </>
    );
}
