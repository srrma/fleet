import { useEffect, useMemo, useState } from 'react';
import { QueryError } from '@/components/query-error';
import { RelTime } from '@/components/rel-time';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
    ChevronRight,
    Loader2,
    MoreHorizontal,
    Pencil,
    Play,
    Plus,
    RefreshCw,
    Search,
    Server,
    Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { api, ApiError, type Host } from '@/lib/api';
import { PageHeader } from '@/components/layout';
import {
    Button,
    Card,
    DropdownMenu,
    DropdownMenuTrigger,
    Empty,
    Input,
    MenuContent,
    MenuItem,
    MenuSeparator,
    Modal,
    StatusBadge,
} from '@/components/ui';
import { HostFormModal } from '@/components/host-form';
import { Sparkline } from '@/components/charts';
import { uptime, statusLabel, countLabel } from '@/lib/format';

export function HostsPage() {
    const [params, setParams] = useSearchParams();
    const navigate = useNavigate();
    const queryClient = useQueryClient();
    const [search, setSearch] = useState('');
    const [formOpen, setFormOpen] = useState(false);
    const [editing, setEditing] = useState<Host | null>(null);
    const [deleting, setDeleting] = useState<Host | null>(null);
    const [busyId, setBusyId] = useState<number | null>(null);
    const [removing, setRemoving] = useState(false);

    const { data, isLoading, isError, error, refetch, isFetching } = useQuery({
        queryKey: ['hosts'],
        queryFn: () => api.get<{ hosts: Host[] }>('/api/hosts'),
        refetchInterval: 15000,
    });

    useEffect(() => {
        if (params.get('add') === '1') {
            setEditing(null);
            setFormOpen(true);
            const next = new URLSearchParams(params);
            next.delete('add');
            setParams(next, { replace: true });
        }
    }, [params, setParams]);

    const hosts = useMemo(() => {
        const list = data?.hosts ?? [];
        const q = search.trim().toLowerCase();
        if (!q) return list;
        return list.filter((h) => `${h.name} ${h.address} ${h.tags.join(' ')} ${h.os ?? ''}`.toLowerCase().includes(q));
    }, [data, search]);

    const refresh = () => {
        void refetch();
        void queryClient.invalidateQueries({ queryKey: ['overview'] });
    };

    const collect = async (host: Host) => {
        setBusyId(host.id);
        try {
            await api.post(`/api/hosts/${host.id}/collect`);
            toast.success(`${host.name} collected`);
            refresh();
        } catch (err) {
            toast.error(err instanceof ApiError ? err.message : 'Collection failed');
        } finally {
            setBusyId(null);
        }
    };

    const test = async (host: Host) => {
        const id = toast.loading(`Testing ${host.name}…`);
        try {
            const result = await api.post<{ ok: boolean; output?: string; error?: string }>(
                `/api/hosts/${host.id}/test`,
            );
            if (result.ok) toast.success(`SSH OK · ${result.output?.split('\n')[0] ?? host.address}`, { id });
            else toast.error(result.error ?? 'SSH failed', { id });
        } catch (err) {
            toast.error(err instanceof ApiError ? err.message : 'SSH failed', { id });
        }
    };

    const remove = async () => {
        if (!deleting) return;
        setRemoving(true);
        try {
            await api.del(`/api/hosts/${deleting.id}`);
            toast.success(`Deleted ${deleting.name}`);
            setDeleting(null);
            refresh();
        } catch (err) {
            toast.error(err instanceof ApiError ? err.message : 'Could not delete host.');
        } finally {
            setRemoving(false);
        }
    };

    if (isError) {
        return (
            <div>
                <PageHeader title="Hosts" />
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
                title="Hosts"

                actions={
                    <>
                        <Button
                            size="sm"
                            variant="ghost"
                            onClick={refresh}
                            disabled={isFetching}
                            aria-label="Reload hosts"
                        >
                            <RefreshCw className={isFetching ? 'size-3.5 animate-spin' : 'size-3.5'} />
                        </Button>
                        <Button
                            variant="primary"
                            size="sm"
                            onClick={() => {
                                setEditing(null);
                                setFormOpen(true);
                            }}
                        >
                            <Plus className="size-3.5" /> Add host
                        </Button>
                    </>
                }
            />

            <div className="mb-3 flex items-center gap-2">
                <div className="relative w-full max-w-[280px]">
                    <Search className="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
                    <Input
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        aria-label="Filter hosts"
                        placeholder="Filter hosts…"
                        className="h-8 pl-8"
                    />
                </div>
                <span className="text-[11px] text-muted-foreground">
                    {search
                        ? `${hosts.length} of ${countLabel(data?.hosts.length ?? 0, 'host')}`
                        : `${countLabel(hosts.length, 'host')}`}
                </span>
            </div>

            <Card className="overflow-hidden">
                <div className="lg:min-w-[760px] lg:overflow-x-auto">
                    <div className="hidden grid-cols-[minmax(180px,1.4fr)_110px_120px_100px_90px_90px_120px_36px] items-center gap-3 border-b border-border bg-muted/25 px-4 py-2 text-[11px] font-medium text-muted-foreground lg:grid">
                        <span>Host</span>
                        <span>Status</span>
                        <span>CPU</span>
                        <span>Memory</span>
                        <span>Disk</span>
                        <span>Load</span>
                        <span>Last seen</span>
                        <span />
                    </div>

                    {isLoading ? (
                        <div className="space-y-2 p-4">
                            <div className="skeleton h-9 rounded-lg" />
                            {Array.from({ length: 3 }).map((_, i) => (
                                <div key={i} className="skeleton h-12 rounded-lg" />
                            ))}
                        </div>
                    ) : hosts.length === 0 ? (
                        <Empty
                            icon={<Server />}
                            title={search ? 'No hosts match that filter' : 'No hosts yet'}
                            body={
                                search
                                    ? 'Try a different name or address.'
                                    : 'Add a machine to start collecting metrics.'
                            }
                            action={
                                !search ? (
                                    <Button variant="primary" size="sm" onClick={() => setFormOpen(true)}>
                                        <Plus className="size-3.5" /> Add host
                                    </Button>
                                ) : undefined
                            }
                        />
                    ) : (
                        <>
                            <div className="lg:hidden">
                                {hosts.map((host) => (
                                    <Link
                                        key={host.id}
                                        to={`/hosts/${host.id}`}
                                        className="block border-b border-border/60 px-4 py-3 transition-colors last:border-0 active:bg-muted/30"
                                    >
                                        <div className="flex items-center gap-2">
                                            <StatusBadge
                                                tone={
                                                    host.status === 'up'
                                                        ? 'up'
                                                        : host.status === 'down'
                                                          ? 'down'
                                                          : 'idle'
                                                }
                                            >
                                                {statusLabel(host.status)}
                                            </StatusBadge>
                                            <span className="truncate text-[13px] font-medium" title={host.name}>
                                                {host.name}
                                            </span>
                                            <ChevronRight className="ml-auto size-4 shrink-0 text-muted-foreground" />
                                        </div>
                                        <div className="mt-1 truncate font-mono text-[10px] text-muted-foreground">
                                            {host.username}@{host.address}
                                            {host.port !== 22 ? `:${host.port}` : ''}
                                        </div>
                                        <div className="tabular mt-2 flex items-center gap-4 text-[11px] text-muted-foreground">
                                            <span>CPU {host.sample ? `${Math.round(host.sample.cpu_pct)}%` : '—'}</span>
                                            <span>
                                                Memory {host.sample ? `${Math.round(host.sample.mem_pct)}%` : '—'}
                                            </span>
                                            <span>
                                                Disk {host.sample ? `${Math.round(host.sample.disk_pct)}%` : '—'}
                                            </span>
                                            <span className="ml-auto">{<RelTime ts={host.last_ok_at} />}</span>
                                        </div>
                                    </Link>
                                ))}
                            </div>
                            {hosts.map((host) => (
                                <div
                                    key={host.id}
                                    role="link"
                                    tabIndex={0}
                                    aria-label={`Open ${host.name}`}
                                    onClick={() => navigate(`/hosts/${host.id}`)}
                                    onKeyDown={(e) => {
                                        if (e.key === 'Enter' || e.key === ' ') {
                                            e.preventDefault();
                                            void navigate(`/hosts/${host.id}`);
                                        }
                                    }}
                                    className="hidden cursor-pointer grid-cols-[minmax(180px,1.4fr)_110px_120px_100px_90px_90px_120px_36px] items-center gap-3 border-b border-border/60 px-4 py-2.5 transition-colors last:border-0 hover:bg-muted/25 lg:grid"
                                >
                                    <div className="min-w-0">
                                        <div className="truncate text-[12.5px] font-medium" title={host.name}>
                                            {host.name}
                                        </div>
                                        <div className="truncate font-mono text-[10px] text-muted-foreground">
                                            {host.username}@{host.address}
                                            {host.port !== 22 ? `:${host.port}` : ''}
                                        </div>
                                    </div>
                                    <StatusBadge
                                        tone={host.status === 'up' ? 'up' : host.status === 'down' ? 'down' : 'idle'}
                                    >
                                        {statusLabel(host.status)}
                                    </StatusBadge>
                                    <div className="flex items-center gap-2">
                                        <span className="tabular w-8 text-[12px]">
                                            {host.sample ? `${Math.round(host.sample.cpu_pct)}%` : '—'}
                                        </span>
                                        <Sparkline
                                            values={host.spark}
                                            width={54}
                                            height={18}
                                            tone={host.status === 'down' ? 'danger' : 'accent'}
                                        />
                                    </div>
                                    <span className="tabular text-[12px] text-muted-foreground">
                                        {host.sample ? `${Math.round(host.sample.mem_pct)}%` : '—'}
                                    </span>
                                    <span className="tabular text-[12px] text-muted-foreground">
                                        {host.sample ? `${Math.round(host.sample.disk_pct)}%` : '—'}
                                    </span>
                                    <span className="tabular text-[12px] text-muted-foreground">
                                        {host.sample ? host.sample.load1.toFixed(2) : '—'}
                                    </span>
                                    <div className="text-[10.5px] text-muted-foreground">
                                        <div>{<RelTime ts={host.last_ok_at} />}</div>
                                        <div className="text-[9.5px] text-muted-foreground">
                                            up {uptime(host.uptime_s)}
                                        </div>
                                    </div>
                                    <div onClick={(e) => e.stopPropagation()}>
                                        <DropdownMenu>
                                            <DropdownMenuTrigger asChild>
                                                <Button
                                                    variant="ghost"
                                                    size="icon"
                                                    aria-label={`Actions for ${host.name}`}
                                                >
                                                    {busyId === host.id ? (
                                                        <Loader2 className="size-4 animate-spin" />
                                                    ) : (
                                                        <MoreHorizontal className="size-4" />
                                                    )}
                                                </Button>
                                            </DropdownMenuTrigger>
                                            <MenuContent>
                                                <MenuItem onSelect={() => collect(host)}>
                                                    <Play /> Collect now
                                                </MenuItem>
                                                <MenuItem onSelect={() => test(host)}>
                                                    <Server /> Test SSH
                                                </MenuItem>
                                                <MenuItem
                                                    onSelect={() => {
                                                        setEditing(host);
                                                        setFormOpen(true);
                                                    }}
                                                >
                                                    <Pencil /> Edit
                                                </MenuItem>
                                                <MenuSeparator />
                                                <MenuItem danger onSelect={() => setDeleting(host)}>
                                                    <Trash2 /> Delete
                                                </MenuItem>
                                            </MenuContent>
                                        </DropdownMenu>
                                    </div>
                                </div>
                            ))}
                        </>
                    )}
                </div>
            </Card>

            <HostFormModal
                open={formOpen}
                onOpenChange={setFormOpen}
                host={editing}
                onSaved={() => {
                    refresh();
                    toast.success(editing ? 'Host updated' : 'Host added');
                }}
            />

            <Modal
                open={!!deleting}
                onOpenChange={(open) => !open && setDeleting(null)}
                title={`Delete ${deleting?.name ?? 'host'}?`}
                description="Its metrics and services are removed. The machine itself is untouched."
                footer={
                    <>
                        <Button onClick={() => setDeleting(null)}>Cancel</Button>
                        <Button variant="danger" onClick={remove} disabled={removing}>
                            {removing ? <Loader2 className="size-3.5 animate-spin" /> : <Trash2 className="size-3.5" />}{' '}
                            Delete host
                        </Button>
                    </>
                }
            >
                <p className="text-[12px] text-muted-foreground">
                    Any app that includes services from this host will lose those entries. This cannot be undone.
                </p>
            </Modal>
        </div>
    );
}
