import { useMemo, useRef, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { QueryError } from '@/components/query-error';
import { RelTime } from '@/components/rel-time';
import {
    ArrowLeft,
    Cpu,
    FileText,
    HardDrive,
    Loader2,
    MemoryStick,
    Network,
    Pencil,
    Play,
    RefreshCw,
    RotateCw,
    Square,
    Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { api, ApiError, type Host, type Service } from '@/lib/api';
import { PageHeader } from '@/components/layout';
import { Badge, Button, Card, CardHeader, Empty, Modal, StatusBadge, StatusDot, Tip } from '@/components/ui';
import { Meter } from '@/components/metrics';
import { MetricArea, Sparkline } from '@/components/charts';
import { HostFormModal } from '@/components/host-form';
import { bytes, pct, stateTone, uptime, statusLabel } from '@/lib/format';
import { cn } from '@/lib/utils';

type SampleRow = {
    ts: number;
    cpu_pct: number;
    cpu_max: number;
    load1: number;
    mem_used: number;
    mem_total: number;
    disk_used: number;
    disk_total: number;
    net_rx: number;
    net_tx: number;
};

const ranges = [
    { id: '1h', label: '1h', hours: 1 },
    { id: '6h', label: '6h', hours: 6 },
    { id: '24h', label: '24h', hours: 24 },
    { id: '7d', label: '7d', hours: 168 },
];

function LogsModal({
    hostId,
    unit,
    label,
    onClose,
}: {
    hostId: number;
    unit: string;
    label: string;
    onClose: () => void;
}) {
    const [nonce, setNonce] = useState(0);
    const preRef = useRef<HTMLPreElement>(null);
    const { data, isFetching } = useQuery({
        queryKey: ['logs', hostId, unit, nonce],
        queryFn: () =>
            api.get<{ lines: string[] }>(`/api/hosts/${hostId}/logs?unit=${encodeURIComponent(unit)}&lines=300`),
        staleTime: 0,
    });

    return (
        <Modal
            open
            onOpenChange={(open) => !open && onClose()}
            title={label}
            description={`journal / supervisor output · ${unit}`}
            wide
            footer={
                <>
                    <Button onClick={onClose}>Close</Button>
                    <Button variant="primary" onClick={() => setNonce((n) => n + 1)} disabled={isFetching}>
                        <RefreshCw className={cn('size-4', isFetching && 'animate-spin')} /> Reload
                    </Button>
                </>
            }
        >
            <pre
                ref={preRef}
                className="max-h-[55vh] overflow-auto rounded-lg border border-border bg-background p-3 font-mono text-[10.5px] leading-[1.65] text-muted-foreground"
            >
                {isFetching && !data ? 'Loading…' : data?.lines.join('\n') || '(no output)'}
            </pre>
        </Modal>
    );
}

export function HostDetail() {
    const { id } = useParams();
    const hostId = Number(id);
    const navigate = useNavigate();
    const queryClient = useQueryClient();
    const [range, setRange] = useState('24h');
    const [editOpen, setEditOpen] = useState(false);
    const [deleteOpen, setDeleteOpen] = useState(false);
    const [logs, setLogs] = useState<{ unit: string; label: string } | null>(null);
    const [actionId, setActionId] = useState<number | null>(null);
    const [removing, setRemoving] = useState(false);
    const [collecting, setCollecting] = useState(false);

    const hours = ranges.find((r) => r.id === range)?.hours ?? 24;

    const { data, isLoading, isError, error, refetch, isFetching } = useQuery({
        queryKey: ['host', String(hostId)],
        queryFn: () => api.get<{ host: Host; services: Service[] }>(`/api/hosts/${hostId}`),
        refetchInterval: 15000,
        enabled: Number.isFinite(hostId),
    });

    const {
        data: samples,
        isError: samplesError,
        error: samplesQueryError,
        refetch: refetchSamples,
    } = useQuery({
        queryKey: ['host-samples', hostId, range],
        queryFn: () => api.get<{ samples: SampleRow[] }>(`/api/hosts/${hostId}/samples?hours=${hours}&points=180`),
        refetchInterval: 30000,
        enabled: Number.isFinite(hostId),
    });

    const chartData = useMemo(
        () =>
            (samples?.samples ?? []).map((s) => ({
                label:
                    hours > 48
                        ? new Date(s.ts * 1000).toLocaleDateString(undefined, { month: 'short', day: 'numeric' })
                        : new Date(s.ts * 1000).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' }),
                cpu: Math.round(s.cpu_pct * 10) / 10,
                memory: Math.round(pct(s.mem_used, s.mem_total) * 10) / 10,
                disk: Math.round(pct(s.disk_used, s.disk_total) * 10) / 10,
            })),
        [samples, hours],
    );

    const host = data?.host;
    const services = data?.services ?? [];

    const refresh = () => {
        void refetch();
        void queryClient.invalidateQueries({ queryKey: ['host-samples', hostId] });
        void queryClient.invalidateQueries({ queryKey: ['overview'] });
    };

    const collect = async () => {
        if (!host) return;
        const toastId = toast.loading(`Collecting from ${host.name}…`);
        setCollecting(true);
        try {
            await api.post(`/api/hosts/${host.id}/collect`);
            toast.success(`Collected from ${host.name}`, { id: toastId });
            refresh();
        } catch (err) {
            toast.error(err instanceof ApiError ? err.message : 'Collection failed', { id: toastId });
        } finally {
            setCollecting(false);
        }
    };

    const act = async (service: Service, action: 'start' | 'stop' | 'restart') => {
        setActionId(service.id);
        try {
            const result = await api.post<{ ok: boolean; output: string }>(`/api/services/${service.id}/action`, {
                action,
            });
            if (result.ok) toast.success(`${action} ${service.label}`);
            else toast.error(result.output || `${action} failed`);
            setTimeout(refresh, 800);
        } catch (err) {
            toast.error(err instanceof ApiError ? err.message : 'Action failed');
        } finally {
            setActionId(null);
        }
    };

    const remove = async () => {
        if (!host) return;
        setRemoving(true);
        try {
            await api.del(`/api/hosts/${host.id}`);
            toast.success(`Deleted ${host.name}`);
            void navigate('/hosts');
        } catch (err) {
            toast.error(err instanceof ApiError ? err.message : 'Could not delete host.');
        } finally {
            setRemoving(false);
        }
    };

    if (isError) {
        return (
            <QueryError message={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />
        );
    }

    if (isLoading || !host) {
        return (
            <div>
                <div className="skeleton mb-4 h-5 w-24 rounded" />
                <div className="skeleton mb-5 h-10 w-64 rounded-lg" />
                <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
                    {Array.from({ length: 4 }).map((_, i) => (
                        <div key={i} className="skeleton h-[90px] rounded-xl" />
                    ))}
                </div>
            </div>
        );
    }

    const s = host.sample;
    const memPct = s ? pct(s.mem_used, s.mem_total) : 0;

    return (
        <div>
            <Link
                to="/hosts"
                className="mb-3 inline-flex items-center gap-1.5 text-[11px] text-muted-foreground transition-colors hover:text-foreground"
            >
                <ArrowLeft className="size-3" /> Hosts
            </Link>

            <PageHeader
                title={host.name}

                actions={
                    <>
                        <Button
                            size="sm"
                            variant="ghost"
                            onClick={refresh}
                            disabled={isFetching}
                            aria-label="Reload host"
                        >
                            <RefreshCw className={cn('size-3.5', isFetching && 'animate-spin')} />
                        </Button>
                        <Button size="sm" variant="outline" onClick={collect} disabled={collecting}>
                            {collecting ? <Loader2 className="size-3.5 animate-spin" /> : <Play className="size-3.5" />}{' '}
                            Collect now
                        </Button>
                        <Button size="sm" variant="outline" onClick={() => setEditOpen(true)}>
                            <Pencil className="size-3.5" /> Edit
                        </Button>
                        <Button size="sm" variant="ghost" onClick={() => setDeleteOpen(true)} aria-label="Delete host">
                            <Trash2 className="size-3.5" />
                        </Button>
                    </>
                }
            />

            <div className="mb-5 flex flex-wrap items-center gap-2 text-[11px] text-muted-foreground">
                <StatusBadge tone={host.status === 'up' ? 'up' : host.status === 'down' ? 'down' : 'idle'}>
                    {statusLabel(host.status)}
                </StatusBadge>
                <span className="font-mono">
                    {host.username}@{host.address}
                    {host.port !== 22 ? `:${host.port}` : ''}
                </span>
                <span className="text-muted-foreground">·</span>
                <span>{host.virt ?? 'bare metal'}</span>
                <span className="text-muted-foreground">·</span>
                <span>up {uptime(host.uptime_s)}</span>
                {host.tags.map((tag) => (
                    <Badge key={tag} tone="outline">
                        {tag}
                    </Badge>
                ))}
            </div>

            <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
                <div className="rounded-xl border border-border bg-card px-4 py-3.5">
                    <div className="flex items-center justify-between">
                        <span className="text-[11.5px] text-muted-foreground">CPU</span>
                        <Cpu className="size-3.5 text-muted-foreground" />
                    </div>
                    <div className="mt-2 flex items-end justify-between gap-2">
                        <div>
                            <span className="tabular text-[24px] font-semibold leading-none tracking-[-0.03em]">
                                {s ? Math.round(s.cpu_pct) : '—'}
                            </span>
                            <span className="ml-0.5 text-[11px] text-muted-foreground">%</span>
                        </div>
                        <Sparkline values={host.spark} width={72} height={26} />
                    </div>
                    <div className="mt-1.5 text-[10.5px] text-muted-foreground">
                        load {s ? s.load1.toFixed(2) : '—'} / {s ? s.load5.toFixed(2) : '—'}
                    </div>
                </div>

                <div className="rounded-xl border border-border bg-card px-4 py-3.5">
                    <div className="flex items-center justify-between">
                        <span className="text-[11.5px] text-muted-foreground">Memory</span>
                        <MemoryStick className="size-3.5 text-muted-foreground" />
                    </div>
                    <div className="mt-2 flex items-baseline gap-1">
                        <span className="tabular text-[24px] font-semibold leading-none tracking-[-0.03em]">
                            {s ? Math.round(memPct) : '—'}
                        </span>
                        <span className="text-[11px] text-muted-foreground">%</span>
                    </div>
                    <div className="mt-2.5">
                        <Meter
                            label=""
                            value={memPct}
                            detail={s ? `${bytes(s.mem_used)} / ${bytes(s.mem_total)}` : '—'}
                        />
                    </div>
                </div>

                <div className="rounded-xl border border-border bg-card px-4 py-3.5">
                    <div className="flex items-center justify-between">
                        <span className="text-[11.5px] text-muted-foreground">Disk</span>
                        <HardDrive className="size-3.5 text-muted-foreground" />
                    </div>
                    <div className="mt-2 flex items-baseline gap-1">
                        <span className="tabular text-[24px] font-semibold leading-none tracking-[-0.03em]">
                            {s ? Math.round(s.disk_pct) : '—'}
                        </span>
                        <span className="text-[11px] text-muted-foreground">%</span>
                    </div>
                    <div className="mt-2.5">
                        <Meter
                            label=""
                            value={s?.disk_pct ?? 0}
                            detail={s ? `${bytes(s.disk_used)} / ${bytes(s.disk_total)}` : '—'}
                        />
                    </div>
                </div>

                <div className="rounded-xl border border-border bg-card px-4 py-3.5">
                    <div className="flex items-center justify-between">
                        <span className="text-[11.5px] text-muted-foreground">Network</span>
                        <Network className="size-3.5 text-muted-foreground" />
                    </div>
                    <div className="mt-2 grid grid-cols-2 gap-2">
                        <div>
                            <div className="tabular text-[15px] font-medium">{s ? bytes(s.net_rx) : '—'}</div>
                            <div className="text-[10.5px] text-muted-foreground">Received</div>
                        </div>
                        <div>
                            <div className="tabular text-[15px] font-medium">{s ? bytes(s.net_tx) : '—'}</div>
                            <div className="text-[10.5px] text-muted-foreground">Sent</div>
                        </div>
                    </div>
                    <div className="mt-1.5 text-[10.5px] text-muted-foreground">
                        last seen <RelTime ts={host.last_ok_at} />
                    </div>
                </div>
            </div>

            {host.last_error ? (
                <div className="mt-3 rounded-lg border border-danger/20 bg-danger-soft px-3 py-2 text-[11.5px] text-danger">
                    {host.last_error}
                </div>
            ) : null}

            <div className="mt-5 grid gap-5 xl:grid-cols-[minmax(0,1fr)_320px]">
                <div className="min-w-0 space-y-5">
                    <Card>
                        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border px-4 py-2.5">
                            <div>
                                <h2 className="text-[12px] font-semibold">Utilization</h2>
                            </div>
                            <div
                                className="inline-flex h-8 items-center gap-0.5 rounded-lg border border-border bg-muted/50 p-0.5"
                                role="group"
                                aria-label="Time range"
                            >
                                {ranges.map((r) => (
                                    <button
                                        key={r.id}
                                        type="button"
                                        aria-pressed={range === r.id}
                                        onClick={() => setRange(r.id)}
                                        className={cn(
                                            'rounded-md px-2.5 py-1 text-[12px] font-medium transition-colors',
                                            range === r.id
                                                ? 'bg-card text-foreground shadow-sm'
                                                : 'text-muted-foreground hover:text-foreground',
                                        )}
                                    >
                                        {r.label}
                                    </button>
                                ))}
                            </div>
                        </div>
                        <div className="px-2 pb-2 pt-3">
                            {samplesError ? (
                                <QueryError
                                    message={samplesQueryError instanceof Error ? samplesQueryError.message : undefined}
                                    onRetry={() => void refetchSamples()}
                                />
                            ) : (
                                <MetricArea
                                    data={chartData}
                                    series={[
                                        { key: 'cpu', label: 'CPU', color: 'var(--accent)' },
                                        { key: 'memory', label: 'Memory', color: '#7aa2f7' },
                                    ]}
                                    height={210}
                                />
                            )}
                        </div>
                        <div className="flex items-center gap-4 border-t border-border px-4 py-2 text-[10.5px] text-muted-foreground">
                            <span className="flex items-center gap-1.5">
                                <span className="size-1.5 rounded-full bg-accent" /> CPU
                            </span>
                            <span className="flex items-center gap-1.5">
                                <span className="size-1.5 rounded-full bg-[#7aa2f7]" /> Memory
                            </span>
                        </div>
                    </Card>

                    <Card>
                        <CardHeader
                            title="Services"
                            meta={`${services.length} discovered · ${host.manager === 'systemd' ? 'systemd' : 'supervisor'}`}
                        />
                        {services.length === 0 ? (
                            <Empty
                                icon={<Cpu />}
                                title="No services discovered"
                                body="Services appear after the first collection."
                            />
                        ) : (
                            <div className="divide-y divide-border/60 border-t border-border">
                                {services.map((service) => {
                                    const tone = stateTone(service.state);
                                    return (
                                        <div
                                            key={service.id}
                                            className="flex items-center gap-3 px-4 py-2.5 hover:bg-muted/20"
                                        >
                                            <StatusDot tone={tone === 'idle' ? 'idle' : tone} />
                                            <div className="min-w-0 flex-1">
                                                <div className="flex items-center gap-2">
                                                    <span className="truncate text-[12px] font-medium">
                                                        {service.label}
                                                    </span>
                                                    {service.pinned ? <Badge tone="accent">pinned</Badge> : null}
                                                    {service.enabled === false ? (
                                                        <Badge tone="outline">disabled</Badge>
                                                    ) : null}
                                                </div>
                                                <div className="truncate font-mono text-[10px] text-muted-foreground">
                                                    {service.name} · {service.sub_state || service.state}
                                                </div>
                                            </div>
                                            <StatusBadge tone={tone}>{statusLabel(service.state)}</StatusBadge>
                                            <div className="flex items-center gap-0.5">
                                                <Tip label="Start">
                                                    <Button
                                                        variant="ghost"
                                                        size="icon"
                                                        disabled={
                                                            actionId === service.id || service.state === 'running'
                                                        }
                                                        onClick={() => act(service, 'start')}
                                                        aria-label={`Start ${service.label}`}
                                                    >
                                                        {actionId === service.id ? (
                                                            <Loader2 className="size-3.5 animate-spin" />
                                                        ) : (
                                                            <Play className="size-3.5" />
                                                        )}
                                                    </Button>
                                                </Tip>
                                                <Tip label="Restart">
                                                    <Button
                                                        variant="ghost"
                                                        size="icon"
                                                        disabled={actionId === service.id}
                                                        onClick={() => act(service, 'restart')}
                                                        aria-label={`Restart ${service.label}`}
                                                    >
                                                        <RotateCw className="size-3.5" />
                                                    </Button>
                                                </Tip>
                                                <Tip label="Stop">
                                                    <Button
                                                        variant="ghost"
                                                        size="icon"
                                                        disabled={
                                                            actionId === service.id || service.state === 'stopped'
                                                        }
                                                        onClick={() => act(service, 'stop')}
                                                        aria-label={`Stop ${service.label}`}
                                                    >
                                                        <Square className="size-3.5" />
                                                    </Button>
                                                </Tip>
                                                <Tip label="Logs">
                                                    <Button
                                                        variant="ghost"
                                                        size="icon"
                                                        onClick={() =>
                                                            setLogs({ unit: service.name, label: service.label })
                                                        }
                                                        aria-label={`Logs for ${service.label}`}
                                                    >
                                                        <FileText className="size-3.5" />
                                                    </Button>
                                                </Tip>
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        )}
                    </Card>
                </div>

                <div className="space-y-5">
                    <Card>
                        <CardHeader title="System" />
                        <dl className="space-y-2.5 border-t border-border px-4 py-3 text-[11.5px]">
                            {[
                                ['Hostname', host.name],
                                ['Address', host.address],
                                ['OS', host.os ?? '—'],
                                ['Kernel', host.kernel ?? '—'],
                                ['Virtualization', host.virt ?? '—'],
                                ['CPU', host.cpu_model ?? '—'],
                                ['Cores', host.cores ? String(host.cores) : '—'],
                                ['Memory', host.mem_total ? bytes(host.mem_total) : '—'],
                                ['Disk', host.disk_total ? bytes(host.disk_total) : '—'],
                                ['Manager', host.manager ?? '—'],
                            ].map(([term, value]) => (
                                <div key={term} className="flex items-baseline justify-between gap-3">
                                    <dt className="shrink-0 text-muted-foreground">{term}</dt>
                                    <dd className="truncate text-right font-medium">{value}</dd>
                                </div>
                            ))}
                        </dl>
                    </Card>
                </div>
            </div>

            <HostFormModal
                open={editOpen}
                onOpenChange={setEditOpen}
                host={host}
                onSaved={() => {
                    refresh();
                    toast.success('Host updated');
                }}
            />

            <Modal
                open={deleteOpen}
                onOpenChange={setDeleteOpen}
                title={`Delete ${host.name}?`}
                description="This only deletes Fleet's record. The machine is not changed."
                footer={
                    <>
                        <Button onClick={() => setDeleteOpen(false)}>Cancel</Button>
                        <Button variant="danger" onClick={remove} disabled={removing}>
                            {removing ? <Loader2 className="size-3.5 animate-spin" /> : <Trash2 className="size-3.5" />}{' '}
                            Delete
                        </Button>
                    </>
                }
            >
                <p className="text-[12px] text-muted-foreground">
                    Any app that includes services from this host will lose those entries. This cannot be undone.
                </p>
            </Modal>

            {logs ? (
                <LogsModal hostId={host.id} unit={logs.unit} label={logs.label} onClose={() => setLogs(null)} />
            ) : null}
        </div>
    );
}
